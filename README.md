# Mailstead

Mailstead is a complete mail server in a single program. You install one file, open it in your browser, and a setup wizard walks you through the rest: it connects to MongoDB, creates your administrator account, and drops you into a dashboard where you add your domains. For each domain it lists the DNS records to create, checks them for you, gets TLS certificates from Let's Encrypt and signs your email with DKIM.

![The Mailstead dashboard, showing domains, mailboxes, the outgoing queue, storage and two weeks of email activity](.github/dashboard.png)

- **Receive email** for any number of domains, with SPF, DKIM and DMARC checks on everything that arrives. Email that fails the sender's DMARC policy is rejected or put in Junk, as the policy asks.
- **Send email** signed with DKIM, through a queue that retries for three days and tells the sender when something cannot be delivered.
- **Mailboxes** such as `you@example.com` or `support@example.com`, each with its own password, and an optional catch-all mailbox per domain for addresses that don't exist.
- **Aliases and forwarding**: extra addresses such as `sales@example.com` whose email goes to one or more mailboxes, and email forwarded on to addresses on other servers, from an alias or from a mailbox.
- **Webmail** in the dashboard: read, search, file, reply to and forward email, with attachments, and move or delete many emails at once. Mailbox owners can sign in to webmail with their email address.
- **Filters** for each mailbox that move new email to a folder, mark it read or reject it, by the domain it comes from, the server that sends it, its subject or its text.
- **Any email app** over IMAP or POP3 for reading and SMTP for sending, on the standard ports with TLS. Thunderbird, Outlook and many other apps fill in the settings by themselves from just the email address.
- **A REST API and SMTP for apps**: API keys let your own apps send from any address of a domain, such as `alerts@` or `billing@`, without a mailbox for each.
- **A mail log and queue** that show every email in and out, and why anything was rejected or deferred.

## Contents

- [What you need](#what-you-need)
- [Installation](#installation)
- [Setting up a domain](#setting-up-a-domain)
- [Using email apps](#using-email-apps)
- [Filtering email](#filtering-email)
- [Sending with the REST API](#sending-with-the-rest-api)
- [Sending from apps over SMTP](#sending-from-apps-over-smtp)
- [How email is handled](#how-email-is-handled)
- [Configuration](#configuration)
- [Upgrading and backups](#upgrading-and-backups)
- [Troubleshooting](#troubleshooting)
- [Development](#development)

## What you need

- **A Linux server with a public IPv4 address**, such as a VPS. Mailstead also builds for macOS and Windows, but a mail server needs to be reachable from the internet around the clock.
- **Port 25 open in both directions.** Many cloud providers block outgoing connections to port 25 on new accounts; ask yours to unblock it. Without it you can receive email but not send it.
- **Control over reverse DNS** (the PTR record) for the server's IP address, usually in your hosting provider's control panel. Large providers reject email from servers without matching reverse DNS.
- **A domain** whose DNS records you can edit.
- **MongoDB 6 or later**, on the same server or anywhere Mailstead can reach. Follow [MongoDB's installation guide](https://www.mongodb.com/docs/manual/administration/install-on-linux/) for your distribution, then check it is running with `systemctl status mongod`.

Nothing else may be listening on the mail ports. Debian ships Exim and some distributions ship Postfix; remove or disable them first (the install script warns you when it finds one).

## Installation

### With the install script

On the server, run:

```sh
curl -fsSL https://github.com/PassTheMayo/mailstead/releases/latest/download/install.sh | sudo sh
```

The script downloads the right build for your server, creates a `mailstead` system user, installs a systemd service that starts Mailstead at boot, sets up [upgrades from the dashboard](#upgrading-and-backups), and prints the address to open and the **setup code** to enter. It is safe to run again: on a server that already has Mailstead it upgrades the program and restarts it.

Open the address it prints (`http://<your server's IP>/`) and follow the setup wizard:

1. **Setup code.** The code Mailstead printed when it started, so nobody else can set up your server before you. It is also in `/etc/mailstead/setup-code` and in `journalctl -u mailstead`.
2. **Database.** The MongoDB connection string and database name. The defaults work for MongoDB on the same server with no password. Mailstead tests the connection before you continue.
3. **Administrator.** Your first and last name, and the username and password you sign in to the dashboard with.
4. **Server.** The hostname this server introduces itself to other mail servers with, usually `mail.` followed by your main domain, and its public IP address, which Mailstead detects for you. Create an A record for the hostname and set the server's reverse DNS to it.
5. **Finish.** Mailstead saves its configuration to `/etc/mailstead/config.yml`, starts the mail services and signs you in.

### By hand

Download the binary for your platform from the [releases page](https://github.com/PassTheMayo/mailstead/releases), or [build it](#building) yourself, then run it as root (it needs the ports below 1024 and writes to `/etc/mailstead`):

```sh
sudo ./mailstead
```

To keep the configuration somewhere else, give it a directory with `-dir`, or set `MAILSTEAD_DIR`:

```sh
./mailstead -dir ./data
```

To use the install script with a binary you built, run it from the repository with `sudo MAILSTEAD_BINARY=bin/mailstead ./install.sh`.

### Ports

Open these ports in your firewall:

| Port | Used for |
| --- | --- |
| 25 | Receiving email from other mail servers |
| 80 | The web interface, and Let's Encrypt checking your domains |
| 443 | The web interface over HTTPS, and email apps looking up their settings |
| 465, 587 | Sending email from email apps (SSL/TLS and STARTTLS) |
| 993, 143 | Reading email in email apps over IMAP (SSL/TLS and STARTTLS) |
| 995, 110 | Downloading email over POP3 (SSL/TLS and STARTTLS) |

With `ufw`, for example: `sudo ufw allow 25,80,443,465,587,993,995/tcp`.

## Setting up a domain

In the dashboard, open **Domains** and choose **Add Domain**. Enter the domain your addresses end with, such as `example.com`. Mailstead creates its DKIM key and shows the records to add at your DNS provider:

| Record | Name | Value | Why |
| --- | --- | --- | --- |
| A | `mail.example.com` | the server's IPv4 address | The name of your domain's mail server, which other servers and email apps connect to |
| AAAA | `mail.example.com` | the server's IPv6 address | Only when the server has IPv6 set up |
| MX | `example.com` | `mail.example.com`, priority 10 | Tells other servers to deliver your email here |
| TXT | `example.com` | `v=spf1 mx -all`, plus `ip6:` and the server's IPv6 address when it has one | SPF: only your mail server may send your email |
| TXT | `mailstead._domainkey.example.com` | `v=DKIM1; k=rsa; p=…` | DKIM: the key your email is signed with |
| TXT | `_dmarc.example.com` | `v=DMARC1; p=quarantine; adkim=r; aspf=r` | DMARC: what receivers should do with email that fails SPF and DKIM (recommended) |
| CNAME | `autoconfig.example.com` | `mail.example.com` | Where Thunderbird and many other email apps look up the server settings (recommended) |
| CNAME | `autodiscover.example.com` | `mail.example.com` | Where Outlook looks up the server settings (recommended) |

The domain's page has copy buttons for every name and value. Most DNS providers want names relative to the domain (`mail`, `@`, `mailstead._domainkey`, `_dmarc`, `autoconfig`, `autodiscover`); the page shows both forms. If you already have an SPF record, keep a single one and add `mx` and any `ip4:` or `ip6:` entries the page lists to it rather than creating a second.

Choose **Check Records**, or just wait: Mailstead checks domains still being set up every five minutes. It asks public DNS resolvers, so new records show up as soon as your DNS provider publishes them. Once every required record is found, the domain is verified and Mailstead gets a TLS certificate for `mail.example.com` from Let's Encrypt, which it renews by itself. It gets one for `autoconfig.example.com` and `autodiscover.example.com` too, once their records are found. Let's Encrypt connects to port 80 to check the domain, so that port must be reachable.

Then open the domain's **Mailboxes** tab and create the addresses you want. Under **Settings** you can choose a catch-all mailbox, which receives email to addresses of the domain that have no mailbox.

For an address that doesn't need its own sign-in, create an alias on the **Aliases** tab instead. An alias sends its email on to the addresses you list: mailboxes and other aliases on this server, and addresses on other servers, which the email is forwarded to. To forward a mailbox's email somewhere else, such as a Gmail address, choose **Forwarding** in the mailbox's menu, and turn off **Keep a copy** if the mailbox shouldn't store it too.

The **Settings** page in the sidebar runs the server-wide checks: whether the hostname points to the server, whether reverse DNS matches it, and whether outgoing connections to port 25 are blocked.

## Using email apps

Every mailbox works in Outlook, Apple Mail, Thunderbird, phone mail apps and anything else that speaks IMAP, POP3 and SMTP. The domain's **Setup** page shows these settings with the right server name:

| | Server | Port and security |
| --- | --- | --- |
| IMAP (reading) | `mail.example.com` | 993 SSL/TLS, or 143 STARTTLS |
| POP3 (downloading) | `mail.example.com` | 995 SSL/TLS, or 110 STARTTLS |
| SMTP (sending) | `mail.example.com` | 465 SSL/TLS, or 587 STARTTLS |

The username is the full email address and the password is the mailbox's password. Sending needs authentication, with the same details. Signing in is only possible over an encrypted connection, and ten wrong passwords from one address block it for fifteen minutes, across webmail, IMAP, POP3 and SMTP.

A mailbox that only one app or server sends with, such as a website's contact form, can be limited to signing in to SMTP from that machine's addresses: choose **SMTP Access** in the mailbox's menu and list the IPv4 and IPv6 addresses, or CIDR ranges such as `203.0.113.0/24`, it may send from. A sign-in from anywhere else fails just like a wrong password, so it gives nothing away about the password, and counts towards the same limit; the server log (`journalctl -u mailstead`) records why. Webmail, IMAP and POP3 are not limited.

With the `autoconfig` and `autodiscover` records in place, most people never see these settings: Thunderbird, Outlook and many other apps only ask for the email address and password, and look up the rest from the server. Thunderbird and apps that work like it read `https://autoconfig.example.com/mail/config-v1.1.xml` (Mozilla's autoconfig format), and Outlook posts to `https://autodiscover.example.com/autodiscover/autodiscover.xml` (Microsoft's Autodiscover). Both name the server and ports above, with SSL/TLS ports preferred over STARTTLS. Ports turned off in `config.yml` are left out. The **Email app settings** card on the Setup page shows whether each lookup works, which needs its record found and its certificate issued. For a domain that is already verified, choose **Check Records** after adding the records.

IMAP supports folders (including nested ones), flags, search, `IDLE` for instant new-mail notifications, `MOVE` and `UIDPLUS`. Changes made anywhere, in webmail or another app, show up in every connected app.

## Filtering email

Each mailbox can have filters that act on its new email as it arrives. Mailbox owners manage their own in webmail, with **Filters** at the bottom of the sidebar; administrators can also open them from a mailbox's menu on the domain's **Mailboxes** tab.

A filter acts on the email that meets its conditions: every condition you fill in, and any one line of each.

| Condition | An email meets it when |
| --- | --- |
| Sender domain is | It comes from one of the domains, or a subdomain of one, by its `From` address or its envelope sender: `example.com` also matches `news.example.com`. |
| Source IP is | The server that delivers it has one of the IPv4 or IPv6 addresses, or is in one of the CIDR ranges, such as `203.0.113.0/24`. |
| Subject contains | Its subject contains one of the words or phrases, in any case. |
| Body contains | Its text, or the text of its HTML, contains one of the words or phrases, in any case. |

Each condition has an opposite beside it: **Sender domain is not**, **Source IP is not**, **Subject does not contain** and **Body does not contain**, which an email meets when it matches none of the lines. Fill one in with its condition to make an exception, such as email from `example.com` but not from `news.example.com`, or on its own, as in a filter that rejects all email whose source IP is not one of your own servers.

A filter then moves the email to one of the mailbox's folders, marks it as read, or both, or rejects it. The filters run in the order they are listed, which the arrows beside them change, and each one an email meets acts on it, so when two move it, the later one wins. Turn on **Stop processing more filters** to keep the filters after one from running on the email it matches; a filter that rejects an email always stops there.

- **Rejected email** is not stored in the mailbox. When the filters of every mailbox an email would be stored in reject it, Mailstead refuses it, so it isn't forwarded anywhere and the sending server tells its sender it could not be delivered. Otherwise the other mailboxes still get it.
- **Junk stays in Junk**: a filter cannot move email that fails its sender's authentication checks to another folder, so a forged sender cannot use a filter that trusts its domain. Filters can still reject it or mark it read.
- **Email sent from this server** to a mailbox here goes through its filters too, as do the notices Mailstead sends when an email cannot be delivered. Its source IP address is that of the app, email app or browser it was sent from; the notices have none, so a filter with a source IP condition, or its opposite, does not act on them. Its sender is not told when a filter rejects it, but the mail log shows it.
- A filter whose folder was deleted leaves email where it would have gone, and is marked in the list until you choose another folder.
- Filters act on the email a mailbox keeps: a mailbox that forwards without keeping a copy is not filtered. POP3 only downloads the inbox, so it does not see email that filters move to other folders.

The mail log notes which filters each email matched, and which one rejected it.

## Sending with the REST API

Create an API key on the domain's **API keys** tab. A key can send from any address of its domain, and is only shown once, when it is created. To limit where a key can be used from, list the IPv4 and IPv6 addresses, or CIDR ranges such as `203.0.113.0/24`, of the servers that use it, when creating it or later with **Edit or Limit Addresses** in its menu. The limit applies to both the REST API and SMTP. Mailstead goes by the address each connection comes from, so behind a reverse proxy, list the proxy's address.

```sh
curl -X POST https://mail.example.com/api/v1/send \
  -H "Authorization: Bearer ms_..." \
  -H "Content-Type: application/json" \
  -d '{
    "from": "Example <hello@example.com>",
    "to": ["someone@example.org"],
    "subject": "Your order has shipped",
    "text": "Your order is on its way.",
    "html": "<p>Your order is on its way.</p>",
    "attachments": [
      { "filename": "receipt.pdf", "content_type": "application/pdf", "content": "JVBERi0xLjQK..." }
    ]
  }'
```

| Field | Type | |
| --- | --- | --- |
| `from` | string | The sender, with or without a name. Must be an address of the key's domain. |
| `to`, `cc`, `bcc` | string or array of strings | The recipients, with or without names. At least one is needed, and at most 100 in all. |
| `reply_to` | string or array of strings | Optional. Where replies should go. |
| `subject` | string | The subject. |
| `text`, `html` | string | The body as plain text, HTML, or both. With only HTML, a plain text version is made from it. |
| `attachments` | array | Optional. Each has a `filename`, its `content` in base64, and optionally a `content_type`, which is otherwise guessed from the filename. |

A successful request answers `202 Accepted`:

```json
{ "message_id": "1f3a…@example.com", "recipients": ["someone@example.org"] }
```

Email to mailboxes on the server is delivered straight away; email to other servers goes through the queue, where you can follow it on the **Queue** page. Errors answer with a 4xx status and a message saying what to fix, such as `{ "error": "from: this API key can only send from addresses at example.com" }`. A key used from an address it does not allow answers `403 Forbidden`. A request may be up to the maximum message size (25 MB by default) once the attachments are encoded.

## Sending from apps over SMTP

Apps that send through an SMTP server, rather than an API, can sign in as the domain with an API key and send from any address of it, whether or not it has a mailbox:

| Setting | Value |
| --- | --- |
| Server | `mail.example.com`, port 465 (SSL/TLS) or 587 (STARTTLS) |
| Username | The domain's name, such as `example.com` |
| Password | One of the domain's API keys |
| From address | Any address at the domain, such as `alerts@example.com` or `billing@example.com` |

The domain's **API keys** tab shows these settings. Both the envelope sender and the `From` header must be addresses of the key's domain. Wrong keys count towards the same sign-in limit as wrong passwords. A key used from an address it does not allow is refused with `535 5.7.1 This API key cannot be used from` and the address.

To receive replies to those addresses without creating a mailbox for each, choose a catch-all mailbox under the domain's **Settings**: a single `support@example.com` mailbox then gets email to `alerts@`, `billing@` and every other address that has no mailbox or alias of its own.

## How email is handled

**Receiving.** Port 25 only accepts email for addresses of your domains, rejecting everything else, so the server can't be used to relay spam. Email to an address without a mailbox is rejected, unless the domain has a catch-all mailbox. Each email's SPF, DKIM signatures and DMARC alignment are checked and recorded in an `Authentication-Results` header, which webmail shows above the email. When an email fails DMARC and its domain's policy is `reject`, it is refused; with `quarantine`, or when it fails SPF outright without passing DMARC, it goes to Junk. Then each mailbox's [filters](#filtering-email) choose its folder, or reject it.

**Forwarding.** Email to an alias goes to every mailbox it leads to, following aliases of aliases, and each mailbox gets one copy even when several aliases lead to it. Email forwarded to other servers goes through the queue, signed with the forwarding domain's DKIM key. Its envelope sender is rewritten with SRS (the Sender Rewriting Scheme) to an address of the forwarding domain, such as `SRS0=…=example.org=alice@example.com`, so the receiving server's SPF check passes. Bounces sent to that address within 21 days are returned to the original sender, and so is the bounce Mailstead sends itself when a forwarded email can't be delivered. Email that would go to Junk is never forwarded; when it would only have been forwarded, it is refused instead. Email with more than 50 `Received` headers is refused, which stops two servers forwarding to each other from passing an email back and forth forever.

**Sending.** Email sent from webmail, email apps or the API is signed with the domain's DKIM key and delivered straight to each recipient's mail servers, using TLS whenever they offer it. When a server can't be reached or answers with a temporary error, the email is tried again after 1, 5, 15 and 30 minutes, then 1, 2 and 4 hours, and every 4 hours after that, for up to three days. When delivery fails for good, the sender gets an email explaining why, if they have a mailbox here. Sent and failed emails stay on the Queue page for a week.

**Storage.** Domains, mailboxes and email live in MongoDB, with each email's raw message in GridFS. The mail log keeps 30 days of entries.

## Configuration

Everything Mailstead keeps outside the database is in its data directory, `/etc/mailstead` unless you give it another with `-dir`:

| Path | |
| --- | --- |
| `config.yml` | The configuration, written by the setup wizard and the Settings page |
| `dkim/<domain>.pem` | Each domain's DKIM signing key |
| `certs/` | TLS certificates from Let's Encrypt, its account key, and the self-signed certificate used until a real one is issued |
| `srs.key` | The secret that the SRS addresses of forwarded email are signed with, created at the first start |
| `setup-code` | The setup code, until the setup wizard is finished |
| `upgrade-request`, `upgrade-status` | An upgrade asked for from the dashboard, and how it is going, while it runs or after it failed |

`config.yml` looks like this, with every key and its default:

```yaml
hostname: mail.example.com
public_ipv4: 203.0.113.10
public_ipv6: ""
listen_address: ""            # the address every service listens on; empty for all
database:
    uri: mongodb://127.0.0.1:27017
    name: mailstead
ports:                        # set a port to 0 to turn that service off
    http: 80
    https: 443
    smtp: 25
    submission: 587
    submissions: 465
    imap: 143
    imaps: 993
    pop3: 110
    pop3s: 995
max_message_size: 26214400    # in bytes, for received and sent email
acme:
    email: ""                 # optional; Let's Encrypt may send certificate notices here
    directory_url: https://acme-v02.api.letsencrypt.org/directory
dkim_selector: mailstead      # the selector of new domains' DKIM keys
check_for_updates: true       # look for new releases on GitHub at start and every 12 hours
```

The hostname, addresses and certificate email can be changed on the Settings page. Restart Mailstead after editing the file by hand (`sudo systemctl restart mailstead`).

Environment variables override the file without changing it: `MAILSTEAD_HOSTNAME`, `MAILSTEAD_LISTEN_ADDRESS`, `MAILSTEAD_DATABASE_URI`, `MAILSTEAD_DATABASE_NAME`, `MAILSTEAD_ACME_DIRECTORY_URL`, and `MAILSTEAD_HTTP_PORT`, `MAILSTEAD_HTTPS_PORT`, `MAILSTEAD_SMTP_PORT`, `MAILSTEAD_SUBMISSION_PORT`, `MAILSTEAD_SUBMISSIONS_PORT`, `MAILSTEAD_IMAP_PORT`, `MAILSTEAD_IMAPS_PORT`, `MAILSTEAD_POP3_PORT` and `MAILSTEAD_POP3S_PORT`. The port variables also apply before the setup wizard has run, for example to serve the wizard on another port. `MAILSTEAD_DIR` sets the data directory when `-dir` isn't given, and `mailstead -version` prints the version.

## Upgrading and backups

Mailstead looks for a new release on GitHub when it starts and every 12 hours after. When there is one, it says so in its log, and the dashboard sidebar shows it with a link to what's new. On a server set up with the install script, the sidebar's **Upgrade** button installs it: the service, which runs unprivileged, asks systemd to start `mailstead-upgrade.service` as root, which downloads the release, checks it against the SHA-256 checksums GitHub lists for its files, and installs it with the release's own install script, restarting Mailstead. The page reloads once the new version is running. The upgrade logs to `journalctl -u mailstead-upgrade`. To turn the checks off, set `check_for_updates: false` in `config.yml`.

You can also run the install script again to upgrade; it replaces the binary and restarts the service. Either way, your configuration and email are kept. When a new version stores data differently, it updates the database the first time it starts, before the mail services start, and logs each step (`journalctl -u mailstead`).

Back up before upgrading, as below. Once a version has updated the database, older versions refuse to start on it rather than misread data in a layout they don't know. To go back, restore the backup taken before the upgrade, or install the newer version again.

Back up two things: the database, with `mongodump --db mailstead`, and the data directory, `/etc/mailstead`, which holds the DKIM keys your DNS records publish and the SRS key bounces of forwarded email are checked with. To move to a new server, restore both, install Mailstead, and update the A records and reverse DNS to the new address.

## Troubleshooting

Mailstead logs to the system journal: `journalctl -u mailstead -f`. The **Mail log** page shows each email received, rejected, sent, deferred or bounced, with the reason, and the **Overview** lists anything that needs attention.

- **A service shows "Not running" on the Settings page.** Something else is using its port, often Exim or Postfix on port 25. Stop it, then restart Mailstead.
- **Sending stays deferred with connection timeouts.** Your hosting provider is probably blocking outgoing port 25. The deliverability checks on the Settings page test for it.
- **Email you send lands in spam.** Make sure the domain is verified (all DNS records found), reverse DNS matches the hostname, and the DMARC record exists. New servers and IP addresses also need some time to build a reputation.
- **The certificate could not be issued.** Let's Encrypt must reach `mail.<domain>` on port 80. Check the A record and your firewall, then choose Try Again on the domain's page. Until a certificate is issued, email apps see a self-signed certificate and warn about it.
- **You lost the administrator password.** Any other administrator can remove the account and add it again. With no administrator left, stop Mailstead, delete `config.yml` (the database is kept) and finish the setup wizard again with the same database and a new administrator username.

## Development

The repository holds two parts that build into one binary:

| Directory | |
| --- | --- |
| `server/` | The Go server: the SMTP, IMAP and POP3 services, delivery queue, TLS certificates, DNS checks and the HTTP API. It embeds the website from `server/src/web/out`. |
| `website/` | The web interface, a Next.js app exported as static files. |

### Running locally

You need Go 1.27 or later, Node.js 24 or later, and MongoDB. Start the server on unprivileged ports, keeping its data in `./data`:

```sh
cd server
MAILSTEAD_HTTP_PORT=8080 MAILSTEAD_HTTPS_PORT=8443 MAILSTEAD_SMTP_PORT=2525 MAILSTEAD_SUBMISSION_PORT=2587 \
MAILSTEAD_SUBMISSIONS_PORT=2465 MAILSTEAD_IMAP_PORT=2143 MAILSTEAD_IMAPS_PORT=2993 MAILSTEAD_POP3_PORT=2110 \
MAILSTEAD_POP3S_PORT=2995 go run ./src -dir ./data
```

Then run the website's development server, which passes API requests on to the Go server at `http://127.0.0.1:8080` (set `MAILSTEAD_API_URL` to use another address):

```sh
cd website
npm install
npm run dev
```

Open http://localhost:3000 and complete the setup wizard with the setup code from `server/data/setup-code`.

### Building

`make build` at the repository root builds the website, copies it into the server and builds `bin/mailstead` for your platform. `make release VERSION=v1.0.0` builds it for Linux, macOS and Windows on amd64 and arm64 (Windows on amd64 only). The builds look for new releases in `PassTheMayo/mailstead`; a fork sets its own with `REPOSITORY=owner/name`, which the release workflow does for you.

Before sending changes, run the same checks as CI:

```sh
cd website && npm run lint && npm run knip && npm run build
cd server && go vet ./... && go test ./...
```

Pushing a tag such as `v1.0.0` runs the release workflow, which publishes the binaries and the install script as a GitHub release.

### Changing stored data

Fields that are new, and whose empty value keeps the old behavior, need nothing more: documents saved by older versions simply don't have them. To rename a field, change its type or meaning, or change an index's options, add a migration to [`server/src/database/migrations.go`](server/src/database/migrations.go), which explains how to write one. Mailstead runs the migrations a database hasn't had yet when it starts, and records its schema version in the `schema` collection.