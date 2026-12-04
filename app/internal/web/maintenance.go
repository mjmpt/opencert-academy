package web

import (
	"context"
	"time"
)

// maintenanceBatch bounds the work of one run, so a backlog never holds the
// database for long; the next run continues.
const maintenanceBatch = 200

// RunMaintenance applies the retention rules of the Privacy Notice once at
// start and then every hour until ctx ends. Each run logs one "maintenance run"
// line with its counts and the consent chain head, so the journal keeps a copy
// of the head outside the database (see store.VerifyConsentChain).
func (s *Server) RunMaintenance(ctx context.Context) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		s.maintain(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// MaintenanceResult holds the counts of one run.
type MaintenanceResult struct {
	Sessions, Tokens                 int64
	Unverified, Warned, InactiveGone int
	ConsentRows                      int
	ConsentHead                      string
	ConsentBreaks                    int
}

func (s *Server) maintain(ctx context.Context) MaintenanceResult {
	var r MaintenanceResult
	var err error
	if r.Sessions, r.Tokens, err = s.st.PurgeExpired(ctx); err != nil {
		s.log.Error("maintenance: purge", "err", err)
	}
	if _, err := s.st.PurgeResetCodes(ctx); err != nil {
		s.log.Error("maintenance: purge reset codes", "err", err)
	}
	if _, err := s.st.PurgeContacts(ctx); err != nil {
		s.log.Error("maintenance: purge contact messages", "err", err)
	}
	// Accounts whose address was never confirmed: no email (we cannot know the
	// address is theirs), just deletion.
	if list, err := s.st.UnverifiedExpired(ctx, maintenanceBatch); err != nil {
		s.log.Error("maintenance: unverified", "err", err)
	} else {
		for _, c := range list {
			if err := s.st.DeleteUserWithConsent(ctx, c.ID, "retention-unverified", "", ""); err != nil {
				s.log.Error("maintenance: delete unverified", "user", c.ID, "err", err)
				continue
			}
			r.Unverified++
		}
	}
	// 24 months without use: one warning email, then deletion 30 days later
	// unless the person signs in (store.MarkActive clears the warning).
	if list, err := s.st.InactiveToWarn(ctx, maintenanceBatch); err != nil {
		s.log.Error("maintenance: inactive", "err", err)
	} else {
		for _, c := range list {
			if err := s.st.MarkInactiveNotice(ctx, c.ID); err != nil {
				s.log.Error("maintenance: mark notice", "user", c.ID, "err", err)
				continue
			}
			s.send(ctx, c.Email, c.Lang, "mail.inactive_subject", "mail.inactive_body", s.cfg.BaseURL+"/"+c.Lang+"/login/")
			r.Warned++
		}
	}
	if list, err := s.st.InactiveToDelete(ctx, maintenanceBatch); err != nil {
		s.log.Error("maintenance: inactive delete", "err", err)
	} else {
		for _, c := range list {
			if err := s.st.DeleteUserWithConsent(ctx, c.ID, "retention-inactive", "", ""); err != nil {
				s.log.Error("maintenance: delete inactive", "user", c.ID, "err", err)
				continue
			}
			s.send(ctx, c.Email, c.Lang, "mail.deleted_inactive_subject", "mail.deleted_inactive_body", s.cfg.BaseURL+"/"+c.Lang+"/signup/")
			r.InactiveGone++
		}
	}
	if rep, err := s.st.VerifyConsentChain(ctx); err != nil {
		s.log.Error("maintenance: consent chain", "err", err)
	} else {
		r.ConsentRows, r.ConsentHead, r.ConsentBreaks = rep.Rows, rep.Head, len(rep.Breaks)
		for _, b := range rep.Breaks {
			s.log.Error("consent chain break", "detail", b.String())
		}
	}
	s.log.Info("maintenance run", "sessions", r.Sessions, "tokens", r.Tokens, "unverified_deleted", r.Unverified,
		"inactive_warned", r.Warned, "inactive_deleted", r.InactiveGone,
		"consent_rows", r.ConsentRows, "consent_head", r.ConsentHead, "consent_breaks", r.ConsentBreaks)
	return r
}
