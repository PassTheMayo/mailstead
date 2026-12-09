# Napkin Runbook

## Curation Rules
- Re-prioritize on every read.
- Keep recurring, high-value notes only.
- Max 10 items per category.
- Each item includes date + "Do instead".

## Execution & Validation (Highest Priority)
1. **[2026-12-02] End-to-end test the server without touching dev data**
   Do instead: write a scratch `config.yml` (spare ports, unused services `0`, `listen_address: 127.0.0.1`, `acme.directory_url: http://127.0.0.1:1/directory`, `check_for_updates: false`, a throwaway `database.name`), run the built binary with `-dir <scratch>`, insert an admin into `users` with `mongosh` (`_id`, `firstName`, `lastName`, `username`, bcrypt `password` from `python3 -c "import bcrypt; ..."`, `createdAt`, `updatedAt`, `lastLoginAt: null`), drive it over HTTP and Python `smtplib`, then kill the process by its port and `dropDatabase()`.
2. **[2026-12-02] Inbound SMTP does real SPF/DKIM/DMARC lookups**
   Do instead: send test mail from `.test` domains (NXDOMAIN, so results are "none"); never from example.com/org/net, whose `-all` SPF and `p=reject` DMARC get test mail rejected or junked. For other source IPs use `smtplib.SMTP(..., source_address=('127.0.0.2', 0))`.
3. **[2026-12-02] The Go binary embeds the website at build time**
   Do instead: for UI checks, `npm run build`, serve `website/out` with a small scratch Go server that tries `name`, `name/index.html`, `name.html` and proxies `/api/` to the test instance; drive it with `playwright-core` installed in the scratchpad. Measure boxes and computed colors (`getBoundingClientRect`, `getComputedStyle`) at 1280px and 390px widths first; take at most one screenshot.

## Dependency Updates
1. **[2026-12-09] ESLint 10 is blocked: no `eslint-plugin-react` release peers it (7.37.5 allows `^9.7`; its `next` tag is an old 7.8 RC)**
   Do instead: run `npx npm-check-updates -u --reject eslint,@eslint/js`, keep both on the latest `^9.x`, and recheck `npm view eslint-plugin-react@latest peerDependencies` before moving them. Keep `@next/eslint-plugin-next` on the same version as `next`.
2. **[2026-12-09] Update everything in one pass: npm, Go (with test deps) and both workflow files**
   Do instead: `npm update && npm audit fix`, `go get -u -t ./... && go mod tidy` (modules shown by `go list -u -m all` that are not in go.mod are graph-only; leave them), bump Actions in `default.yml` and `release.yml`, then run lint, knip, build, vet, test. Never `make website` just to verify (it replaces `server/src/web/out`).

## Shell & Command Reliability
1. **[2026-12-09] `gh` is not installed**
   Do instead: query public GitHub data with `curl -s https://api.github.com/repos/<owner>/<repo>/releases/latest` (or `/releases/tags/<tag>` for a major's breaking-change notes).
2. **[2026-12-02] The no-trailing-newline rule is for JS only**
   Do instead: run `gofmt -w` on new Go files and check `gofmt -l ./src` is empty; write JS/JSX without a final newline (`tail -c1 f | xxd -p` must not print `0a`).
3. **[2026-12-02] Foreground `sleep` is blocked**
   Do instead: wait for a server with `curl -s --retry 20 --retry-connrefused --retry-delay 1 <url>`.

## Domain Behavior Guardrails
1. **[2026-12-02] Every delivery into a mailbox runs its filters**
   Do instead: in any new local delivery path, call `filterEmail(mailbox, email)` first, skip storing when `rejected`, and pass the result to `deliverLocal` (inbound in smtp.go, local sends in sending.go `deliverSent`, bounces in queue.go).
2. **[2026-12-02] Filter conditions come in pairs: a list and its `Not` opposite**
   Do instead: when adding or changing a condition kind, update both lists everywhere: `FilterConditions` (defs.go), `hasConditions` and `matches`/`meets` (filters.go), the normalizing loops in `validateFilter`, `conditionFields`/schema/initialValues/body in FilterDialog.js, `describeConditions` in FiltersDialog.js, and the README table.
3. **[2026-12-08] Webmail's mailbox list carries unread counts but sits beside, not under, each mailbox's queries**
   Do instead: when an action changes a mailbox's emails, invalidate both `['mail', mailboxID]` and `['mail', 'mailboxes']` (see MessageView `refresh`, ComposeDialog send, MessageSelectionActions); unread counts come from `mailStore.UnreadInboxes` (INBOX only), shared with the overview total.
4. **[2026-12-08] Webmail's checked emails live in Webmail, scoped to the folder, and their bulk actions mount twice**
   Do instead: pass `selected`/`onSelectedChange` down instead of adding selection state elsewhere; MessageSelectionActions renders in the preview pane (desktop) and a phone-only bar under the list, so in playwright pick its buttons with `.filter({ visible: true })`.
5. **[2026-12-02] Errors shown on blur swallow clicks in long Formik dialogs**
   Do instead: when controls sit below text fields, show field errors from the first submit (`{ ...formik, touched: formik.submitCount > 0 ? formik.touched : {} }`) and confirm first clicks work in a playwright run.
6. **[2026-12-08] shadcn `SelectItem` puts all children in Radix `ItemText` (its last span), colors every descendant on focus, and item-aligned content has no max width**
   Do instead: right-align extras with `className="*:[span]:last:flex-1"` plus a `flex-1` column; give colored children an important text color (`text-primary-foreground!`); never `truncate`/nowrap item text (it widens the list past a phone screen), let it wrap and check at 390px.
7. **[2026-12-08] The shadcn `Checkbox` draws a check mark on an empty box for `indeterminate`, and a Radix checkbox cannot nest inside a `<button>`**
   Do instead: pass only `true`/`false` (show partial selection in text instead); drive it with `checked` plus `onClick` when the event's modifier keys matter; place it absolutely over a row's button as a sibling (see MessageListItem, FolderList).
8. **[2026-12-02] Radix `SelectItem` cannot have an empty value**
   Do instead: use a sentinel such as `'none'` and map it to `''` in `onValueChange` (see MailboxZoneField).
9. **[2026-12-02] Apostrophes in JSX text fail `react/no-unescaped-entities`**
   Do instead: write UI copy without contractions ("do not", "cannot"), as the rest of the app does; keep possessives inside JS strings.