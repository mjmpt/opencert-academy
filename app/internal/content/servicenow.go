package content

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
)

const serviceNowDocs = "https://www.servicenow.com/docs"
const mapsPath = "/api/khub/maps"

var portalID = regexp.MustCompile(`^[a-zA-Z0-9_~-]+$`)

// ServiceNow serves the same JavaScript shell for many reader URLs. Resolve
// the exact reader path through the portal's public English documentation
// maps, including the release prefix for versioned links. Cache indexes only
// for this check. Never follow an arbitrary URL supplied in the metadata.
func newServiceNowPortal(ctx context.Context, client *http.Client) func(string) (int, string, bool, error) {
	readIndex := func(path string, dest any) error {
		status, body, _, err := fetchRaw(ctx, client, serviceNowDocs+path)
		if err != nil {
			return err
		}
		if status != http.StatusOK {
			return fmt.Errorf("ServiceNow index %s answered %d", path, status)
		}
		if err := json.Unmarshal([]byte(body), dest); err != nil {
			return fmt.Errorf("ServiceNow index %s: %w", path, err)
		}
		return nil
	}
	type topics func() (map[string]string, error)
	loadMaps := sync.OnceValues(func() (map[string]topics, error) {
		var docs []struct {
			ID       string
			Metadata []struct {
				Key    string
				Values []string
			}
		}
		if err := readIndex(mapsPath, &docs); err != nil {
			return nil, err
		}
		index := make(map[string]topics)
		for _, doc := range docs {
			var prefix, locale string
			for _, field := range doc.Metadata {
				if len(field.Values) == 0 {
					continue
				}
				switch field.Key {
				case "ft:prettyUrl":
					prefix = field.Values[0]
				case "ft:locale":
					locale = field.Values[0]
				}
			}
			if prefix == "" || locale != "en-US" || !portalID.MatchString(doc.ID) {
				continue
			}
			path := mapsPath + "/" + doc.ID + "/topics"
			index["/r/"+prefix] = sync.OnceValues(func() (map[string]string, error) {
				var entries []struct{ ReaderURL, ContentAPIEndpoint string }
				if err := readIndex(path, &entries); err != nil {
					return nil, err
				}
				result := make(map[string]string)
				for _, e := range entries {
					id := strings.TrimSuffix(strings.TrimPrefix(e.ContentAPIEndpoint, path+"/"), "/content")
					if portalID.MatchString(id) && e.ContentAPIEndpoint == path+"/"+id+"/content" {
						result[e.ReaderURL] = e.ContentAPIEndpoint
					}
				}
				return result, nil
			})
		}
		return index, nil
	})
	return func(path string) (int, string, bool, error) {
		index, err := loadMaps()
		if err != nil {
			return 0, "", false, err
		}
		reader := strings.TrimPrefix(path, "/docs")
		for prefix := reader; prefix != ""; {
			prefix = prefix[:strings.LastIndex(prefix, "/")]
			if load := index[prefix]; load != nil {
				entries, err := load()
				if err != nil {
					return 0, "", false, err
				}
				if endpoint := entries[reader]; endpoint != "" {
					return fetchPageInfo(ctx, client, serviceNowDocs+endpoint)
				}
				break
			}
		}
		return 0, "", false, fmt.Errorf("reader path missing from ServiceNow documentation index")
	}
}
