---
id: cbr-l-2.6
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-2.6]
lang: en
title: "\"Web application attacks: SQL injection, command injection and cross-site scripting\""
summary: "How SQL injection, OS command injection and cross-site scripting (reflected, stored and DOM-based) work, what they look like in web and WAF logs, and the defenses that stop them."
origin: ai-draft
sources:
  - url: https://owasp.org/www-community/attacks/SQL_Injection
    title: "SQL Injection (OWASP)"
    checked: 2026-11-25
    expect: ["sql injection"]
  - url: https://owasp.org/www-community/attacks/Command_Injection
    title: "Command Injection (OWASP)"
    checked: 2026-11-25
    expect: ["command injection"]
  - url: https://owasp.org/www-community/attacks/xss/
    title: "Cross Site Scripting (OWASP)"
    checked: 2026-11-25
    expect: ["cross-site scripting"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional insurer runs a customer portal where clients look up policies, upload documents and send messages to their agent. Over one weekend, the web application firewall (WAF) logs thousands of blocked requests, and on Monday a customer complains that a pop-up appeared on the message page asking her to re-enter her password. The SOC analyst is asked to go through the logs, identify which attacks were attempted, which might have succeeded, and what the developers should fix first.

## What you need to know

### Why injection works

Web applications take input from users (form fields, URL parameters, headers, cookies, uploaded files) and use it to build database queries, operating system commands or web pages. If the application mixes untrusted input directly into code, an attacker can supply input that the system interprets as code. That is the root of injection attacks and cross-site scripting. OWASP lists injection among the most serious web application risks.

### SQL injection (SQLi)

**SQL injection** inserts SQL syntax into input that the application places into a database query. Example of a vulnerable query built by string concatenation:

```text
query = "SELECT * FROM policies WHERE policy_id = '" + input + "'"
input: 1' OR '1'='1
result: SELECT * FROM policies WHERE policy_id = '1' OR '1'='1'
```

The condition is always true, so the query returns every policy. Variants:

- **Union-based**: appends UNION SELECT to read other tables.
- **Error-based**: provokes database errors that reveal structure.
- **Blind (boolean or time-based)**: asks true/false questions or uses delays such as SLEEP to infer data when no output is shown.

Impact: data theft, data change or deletion, login bypass, sometimes command execution on the database server.

**Defenses**: parameterized queries (prepared statements), stored procedures used safely, input validation, least-privilege database accounts, WAF rules as an extra layer.

### Command injection

**OS command injection** occurs when an application passes user input to a system shell. Shell metacharacters such as `;`, `&&`, `|` and backticks let the attacker append commands.

```text
Application runs: ping -c 1 <user input>
input: 8.8.8.8; cat /etc/passwd
result: ping -c 1 8.8.8.8; cat /etc/passwd
```

Impact: the attacker runs commands with the application's privileges: read files, download malware, open a reverse shell. **Defenses**: avoid calling the shell; use safe library functions; allow-list input; run with least privilege.

### Cross-site scripting (XSS)

**Cross-site scripting** injects malicious script into pages that other users view. The script runs in the victim's browser with the site's trust, so it can read session cookies (unless protected), change the page, show fake login prompts, or act as the user.

| Type | How the script gets in | Example |
|---|---|---|
| Reflected | In a request parameter, echoed back in the response immediately | Malicious link with script in a search parameter |
| Stored (persistent) | Saved on the server and shown to every viewer | Script in a message, comment or profile field |
| DOM-based | Client-side script writes untrusted data into the page | JavaScript reads the URL fragment and inserts it as HTML |

**Defenses**: output encoding for the context (HTML, attribute, JavaScript), input validation, Content Security Policy, HttpOnly and Secure cookie flags, frameworks that escape output by default.

### Comparison

| Attack | Target interpreter | Runs where | Main impact |
|---|---|---|---|
| SQL injection | Database query | Database server | Data theft or change |
| Command injection | OS shell | Web or application server | Server takeover |
| XSS | Browser (HTML/JavaScript) | Victim's browser | Session theft, phishing, actions as user |

### Other injection-style attacks to recognize

The same root cause appears in other places. **LDAP injection** alters directory queries, **XML external entity (XXE)** attacks abuse XML parsers to read local files, and **path traversal** uses sequences such as `../` to reach files outside the web root. **Cross-site request forgery (CSRF)** is different: it tricks a logged-in user's browser into sending a request the user did not intend, and is stopped with anti-CSRF tokens and SameSite cookies. In logs, look for encoded characters such as `%27` (a single quote), `%3C` (`<`) and `%2e%2e%2f` (`../`), which attackers use to slip past simple filters.

## How it works in practice

The analyst reviews the weekend's WAF and web server logs.

```text
WAF log (blocked), Saturday
02:14:07 203.0.113.61 GET /policy?id=1'%20UNION%20SELECT%20username,password%20FROM%20users--  rule=SQLi-942100 action=BLOCK
02:14:09 203.0.113.61 GET /policy?id=1'%20AND%20SLEEP(5)--                                  rule=SQLi-942160 action=BLOCK
03:40:22 203.0.113.61 GET /tools/ping?host=10.0.0.1;cat%20/etc/passwd                        rule=RCE-932100 action=BLOCK

Web server log (allowed), Saturday
04:02:51 198.51.100.23 POST /messages/send  status=200  body contained:
  <img src=x onerror="document.body.innerHTML='<form action=https://login-portal[.]example ...'">
```

### Interpreting the findings

- The SQL injection attempts (union-based and time-based blind) were blocked by the WAF. The analyst still checks the database logs for slow queries around 02:14, in case a variant got through.
- The command injection attempt against the ping tool was blocked. But the existence of a ping tool that accepts a host parameter is a risk; the developers should confirm it does not pass input to a shell.
- The message containing an `onerror` handler was **allowed**. Because messages are stored and displayed to agents and customers, this is **stored XSS**. The script replaced the page with a fake login form posting to an external domain. That explains the customer's pop-up.

### Response

The SOC removes the malicious message, blocks the external domain at the proxy, resets passwords for anyone who submitted the fake form (identified from proxy logs showing posts to that domain), and opens a high-priority defect: encode message output and add a Content Security Policy. The WAF missed the payload because it was written in a form its rules did not match, which is a reminder that a WAF is a layer, not the fix.

## Common pitfalls

- **Relying on a WAF alone.** Fix the code with parameterized queries and output encoding.
- **Confusing reflected and stored XSS.** Stored XSS is saved and affects every viewer; reflected needs the victim to open a crafted link.
- **Assuming blocked means safe.** Check whether other variants were allowed.
- **Running applications as administrator or root.** Least privilege limits command injection damage.
- **Blacklisting characters.** Attackers encode around block lists; use allow lists and safe APIs.

## Exam focus

- Describe SQL injection, command injection and XSS and how each works.
- Recognize each attack from log entries or payload examples.
- Distinguish reflected, stored and DOM-based XSS.
- Match each attack to its main defenses.

## Summary

- Injection happens when untrusted input is executed as code.
- SQL injection targets database queries; parameterized queries stop it.
- Command injection targets the OS shell; avoid the shell and use least privilege.
- XSS runs attacker script in victims' browsers; encode output and use CSP.
- WAF logs show attempts; confirm impact with application and database logs.
