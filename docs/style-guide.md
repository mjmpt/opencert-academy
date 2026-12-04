# OpenCert Academy writing guide

Applies to lessons, questions, explanations, emails and every line of site copy. The lint script (`tools/style/lint.ps1`) checks the mechanical rules. Reviewers check the rest.

## Voice
Write like a senior admin explaining something to a new colleague at the next desk. Plain, direct, a bit dry. No hype, no cheering, no filler.

- Say what the thing does, then why someone would use it, then how it shows up on the exam.
- Prefer a concrete case over a general claim. "A storage account in West Europe goes read-only during a regional outage" beats "storage can be affected by outages".
- One idea per sentence. Most sentences under 25 words.
- Use "you" for the learner. Do not use "we" except when talking about OpenCert Academy itself.
- Do not praise the vendor. "Cloud Run scales to zero" is fine. "Cloud Run's powerful, game-changing scaling" is not.

## Mechanical rules (lint enforced)
- No em dashes and no en dashes. Use a period, comma, colon or parentheses.
- No spaced hyphen as a dash in a sentence (" - "). List bullets are fine.
- No banned phrases. The list lives in `tools/style/banned.txt` and grows as reviewers find new ones.
- No exclamation marks in lessons or questions.
- No ellipsis character (…).

## Structure of a lesson
1. **Scenario** (2 to 4 sentences). A real situation: a ticket, a migration, an audit finding, an outage. Name the company type and the problem, not a cartoon character.
2. **What you need to know.** The concept, mapped to the objective IDs in front matter. Short paragraphs, a diagram if the concept has moving parts.
3. **How it works in the console or CLI.** Real command or click path, checked against current docs.
4. **Exam angle.** What the objective asks you to recognize, compare or decide. Common confusions between similar services.
5. **Sources.** Official doc links, each with the date checked.

## Writing questions
- The stem describes a situation and asks one clear thing. No "Which of the following is NOT..." unless the objective really tests exclusion.
- Every wrong option is plausible to someone who half-knows the topic. No joke options, no "all of the above".
- Options are similar in length and grammar. The correct one should not be the longest one by habit.
- Explanation covers why the right answer is right and why each wrong option is wrong, with a source link.
- Use the product names from the current exam guide (for example, Google's guide dated 2026-08-12 uses "Gemini Enterprise Agent Platform").
- Never write a question based on memory of a real exam item, a forum post about the exam or a dump. If you have taken the exam, write from the docs only.

## Translation
- Product names, CLI commands, API names and portal labels stay in English. Add a short local explanation the first time.
- Translate meaning, not word order. A reviewer fluent in the language signs off before the "reviewed" label appears.
- Arabic and Urdu are right-to-left. Code and commands stay left-to-right inside them.

## Numbers and terms
- Units: GB, TB, ms, Mbps, with a space after the number (`10 GB`).
- Dates in content: `2026-11-21` in data, written out in prose for the reader's locale.
- Prices are never stated in lessons. Link to the vendor pricing page instead.
