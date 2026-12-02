package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"sync"
)

// routes is the handler of every web request, shared by the HTTP and HTTPS servers
var routes = sync.OnceValue(router)

func router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/status", handleGetStatus)

	mux.HandleFunc("POST /api/setup/verify", handlePostSetupVerify)
	mux.HandleFunc("POST /api/setup/database", handlePostSetupDatabase)
	mux.HandleFunc("POST /api/setup/network", handlePostSetupNetwork)
	mux.HandleFunc("POST /api/setup/complete", handlePostSetupComplete)

	mux.HandleFunc("POST /api/auth/login", handlePostLogin)
	mux.HandleFunc("POST /api/auth/logout", handlePostLogout)
	mux.HandleFunc("GET /api/auth/me", handleGetMe)
	mux.HandleFunc("POST /api/auth/password", withSession(handlePostPassword))

	mux.HandleFunc("GET /api/overview", withAdmin(handleGetOverview))

	mux.HandleFunc("GET /api/domains", withAdmin(handleGetDomains))
	mux.HandleFunc("POST /api/domains", withAdmin(handlePostDomains))
	mux.HandleFunc("GET /api/domains/{id}", withAdmin(handleGetDomain))
	mux.HandleFunc("GET /api/domains/{id}/overview", withAdmin(handleGetDomainOverview))
	mux.HandleFunc("PATCH /api/domains/{id}", withAdmin(handlePatchDomain))
	mux.HandleFunc("DELETE /api/domains/{id}", withAdmin(handleDeleteDomain))
	mux.HandleFunc("POST /api/domains/{id}/verify", withAdmin(handlePostDomainVerify))
	mux.HandleFunc("POST /api/domains/{id}/certificate", withAdmin(handlePostDomainCertificate))

	mux.HandleFunc("GET /api/domains/{id}/mailboxes", withAdmin(handleGetMailboxes))
	mux.HandleFunc("POST /api/domains/{id}/mailboxes", withAdmin(handlePostMailboxes))
	mux.HandleFunc("PATCH /api/mailboxes/{id}", withAdmin(handlePatchMailbox))
	mux.HandleFunc("DELETE /api/mailboxes/{id}", withAdmin(handleDeleteMailbox))

	mux.HandleFunc("GET /api/domains/{id}/aliases", withAdmin(handleGetAliases))
	mux.HandleFunc("POST /api/domains/{id}/aliases", withAdmin(handlePostAliases))
	mux.HandleFunc("PATCH /api/aliases/{id}", withAdmin(handlePatchAlias))
	mux.HandleFunc("DELETE /api/aliases/{id}", withAdmin(handleDeleteAlias))

	mux.HandleFunc("GET /api/domains/{id}/api-keys", withAdmin(handleGetAPIKeys))
	mux.HandleFunc("POST /api/domains/{id}/api-keys", withAdmin(handlePostAPIKeys))
	mux.HandleFunc("PATCH /api/api-keys/{id}", withAdmin(handlePatchAPIKey))
	mux.HandleFunc("DELETE /api/api-keys/{id}", withAdmin(handleDeleteAPIKey))

	mux.HandleFunc("GET /api/domains/{id}/zones", withAdmin(handleGetZones))
	mux.HandleFunc("POST /api/domains/{id}/zones", withAdmin(handlePostZones))
	mux.HandleFunc("PATCH /api/zones/{id}", withAdmin(handlePatchZone))
	mux.HandleFunc("DELETE /api/zones/{id}", withAdmin(handleDeleteZone))

	mux.HandleFunc("GET /api/queue", withAdmin(handleGetQueue))
	mux.HandleFunc("POST /api/queue/{id}/retry", withAdmin(handlePostQueueRetry))
	mux.HandleFunc("DELETE /api/queue/{id}", withAdmin(handleDeleteQueueItem))

	mux.HandleFunc("GET /api/logs", withAdmin(handleGetLogs))

	mux.HandleFunc("GET /api/settings", withAdmin(handleGetSettings))
	mux.HandleFunc("PATCH /api/settings", withAdmin(handlePatchSettings))
	mux.HandleFunc("POST /api/settings/checks", withAdmin(handlePostSettingsChecks))
	mux.HandleFunc("POST /api/settings/certificate", withAdmin(handlePostSettingsCertificate))

	mux.HandleFunc("GET /api/updates", withAdmin(handleGetUpdates))
	mux.HandleFunc("POST /api/updates/upgrade", withAdmin(handlePostUpgrade))

	mux.HandleFunc("GET /api/users", withAdmin(handleGetUsers))
	mux.HandleFunc("POST /api/users", withAdmin(handlePostUsers))
	mux.HandleFunc("PATCH /api/users/{id}", withAdmin(handlePatchUser))
	mux.HandleFunc("DELETE /api/users/{id}", withAdmin(handleDeleteUser))

	mux.HandleFunc("GET /api/mail/mailboxes", withSession(handleGetMailMailboxes))
	mux.HandleFunc("GET /api/mail/{mailbox}/folders", withSession(handleGetFolders))
	mux.HandleFunc("POST /api/mail/{mailbox}/folders", withSession(handlePostFolders))
	mux.HandleFunc("PATCH /api/mail/{mailbox}/folders/{folder}", withSession(handlePatchFolder))
	mux.HandleFunc("DELETE /api/mail/{mailbox}/folders/{folder}", withSession(handleDeleteFolder))
	mux.HandleFunc("GET /api/mail/{mailbox}/filters", withSession(handleGetFilters))
	mux.HandleFunc("POST /api/mail/{mailbox}/filters", withSession(handlePostFilters))
	mux.HandleFunc("POST /api/mail/{mailbox}/filters/order", withSession(handlePostFiltersOrder))
	mux.HandleFunc("PATCH /api/mail/{mailbox}/filters/{filter}", withSession(handlePatchFilter))
	mux.HandleFunc("DELETE /api/mail/{mailbox}/filters/{filter}", withSession(handleDeleteFilter))
	mux.HandleFunc("GET /api/mail/{mailbox}/messages", withSession(handleGetMessages))
	mux.HandleFunc("POST /api/mail/{mailbox}/messages/update", withSession(handlePostMessagesUpdate))
	mux.HandleFunc("POST /api/mail/{mailbox}/messages/delete", withSession(handlePostMessagesDelete))
	mux.HandleFunc("GET /api/mail/{mailbox}/messages/{message}", withSession(handleGetMessage))
	mux.HandleFunc("GET /api/mail/{mailbox}/messages/{message}/raw", withSession(handleGetMessageRaw))
	mux.HandleFunc("GET /api/mail/{mailbox}/messages/{message}/attachments/{index}", withSession(handleGetAttachment))
	mux.HandleFunc("POST /api/mail/{mailbox}/send", withSession(handlePostSend))

	mux.HandleFunc("POST /api/v1/send", handlePostAPISend)

	// Where email apps look up a domain's settings: Mozilla's autoconfig paths for Thunderbird and the apps that work
	// like it, and Outlook's Autodiscover path, which some clients capitalize as Exchange does
	mux.HandleFunc("GET /mail/config-v1.1.xml", handleGetAutoconfig)
	mux.HandleFunc("GET /.well-known/autoconfig/mail/config-v1.1.xml", handleGetAutoconfig)
	mux.HandleFunc("POST /autodiscover/autodiscover.xml", handlePostAutodiscover)
	mux.HandleFunc("POST /Autodiscover/Autodiscover.xml", handlePostAutodiscover)

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "Not found")
	})

	mux.Handle("/", webHandler())

	return mux
}

// httpHandler serves port 80: the certificate authority's HTTP-01 challenges once the server is set up, and otherwise
// the web interface, redirecting to HTTPS for names that have a certificate
func httpHandler() http.Handler {
	redirect := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := requestHost(r)
		c := currentConfig()

		if httpsServer != nil && c.Ports.HTTPS == 443 && certManager.IsIssued(host) && r.Header.Get("X-Forwarded-Proto") != "https" {
			http.Redirect(w, r, "https://"+host+r.URL.RequestURI(), http.StatusPermanentRedirect)

			return
		}

		routes().ServeHTTP(w, r)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ready.Load() {
			certManager.HTTPHandler(redirect).ServeHTTP(w, r)

			return
		}

		routes().ServeHTTP(w, r)
	})
}

// recoverHandler turns a panic in a handler into an error response, so one bad request cannot stop the server
func recoverHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				slog.Error("A request handler panicked", slog.String("path", r.URL.Path), slog.String("error", fmt.Sprint(v)), slog.String("stack", string(debug.Stack())))

				if strings.HasPrefix(r.URL.Path, "/api/") {
					writeError(w, http.StatusInternalServerError, "Something went wrong on the server. Check its logs for details.")
				} else {
					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				}
			}
		}()

		next.ServeHTTP(w, r)
	})
}
