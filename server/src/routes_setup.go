package main

import (
	"context"
	"crypto/subtle"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"main/src/config"
	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type setupDatabase struct {
	URI  string `json:"uri"`
	Name string `json:"name"`
}

type setupAdmin struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
	Password  string `json:"password"`
}

type setupServer struct {
	Hostname   string `json:"hostname"`
	PublicIPv4 string `json:"public_ipv4"`
	PublicIPv6 string `json:"public_ipv6"`
	ACMEEmail  string `json:"acme_email"`
}

func handleGetStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"configured":      ready.Load(),
		"version":         version,
		"setup_code_file": setupCodeFile(),
	})
}

// checkSetupCode responds with an error and returns false unless the server still needs setting up and code is the
// setup code. Wrong codes count as failed sign-ins, so the code cannot be guessed.
func checkSetupCode(w http.ResponseWriter, r *http.Request, code string) bool {
	if ready.Load() {
		writeError(w, http.StatusConflict, "Mailstead is already set up")

		return false
	}

	ip := clientIP(r)

	if limiter.blocked(ip) {
		writeError(w, http.StatusTooManyRequests, "Too many wrong codes. Try again in 15 minutes.")

		return false
	}

	normalize := func(value string) string {
		return strings.NewReplacer("-", "", " ", "").Replace(strings.ToUpper(strings.TrimSpace(value)))
	}

	if len(setupCode) < 1 || subtle.ConstantTimeCompare([]byte(normalize(code)), []byte(normalize(setupCode))) != 1 {
		limiter.fail(ip)
		writeError(w, http.StatusForbidden, "That setup code is not right. Check the server's logs or the setup-code file.")

		return false
	}

	return true
}

func handlePostSetupVerify(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if checkSetupCode(w, r, body.Code) {
		w.WriteHeader(http.StatusNoContent)
	}
}

func handlePostSetupDatabase(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code     string        `json:"code"`
		Database setupDatabase `json:"database"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if !checkSetupCode(w, r, body.Code) {
		return
	}

	if message := validateSetupDatabase(body.Database); len(message) > 0 {
		writeError(w, http.StatusBadRequest, message)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// validateSetupDatabase checks the database details and connects to the database, returning what is wrong or ""
func validateSetupDatabase(details setupDatabase) string {
	if !strings.HasPrefix(details.URI, "mongodb://") && !strings.HasPrefix(details.URI, "mongodb+srv://") {
		return "The connection string must start with mongodb:// or mongodb+srv://"
	}

	if len(details.Name) < 1 || strings.ContainsAny(details.Name, `/\. "$`) {
		return "Enter a database name without spaces or the characters / \\ . \" $"
	}

	if err := database.TestConnection(details.URI, details.Name); err != nil {
		return "Could not connect to MongoDB: " + err.Error()
	}

	return ""
}

func handlePostSetupNetwork(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if !checkSetupCode(w, r, body.Code) {
		return
	}

	ipv4 := detectPublicIP("tcp4", "https://api.ipify.org")
	ipv6 := detectPublicIP("tcp6", "https://api6.ipify.org")
	reverseDNS := ""

	if len(ipv4) > 0 {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)

		if names, err := resolver.LookupAddr(ctx, ipv4); err == nil && len(names) > 0 {
			reverseDNS = strings.TrimSuffix(names[0], ".")
		}

		cancel()
	}

	writeJSON(w, http.StatusOK, map[string]string{"public_ipv4": ipv4, "public_ipv6": ipv6, "reverse_dns": reverseDNS})
}

// detectPublicIP asks a public service which address this server's connections come from, over IPv4 or IPv6
func detectPublicIP(network, url string) string {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	client := &http.Client{
		Timeout: 8 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, address string) (net.Conn, error) {
				return dialer.DialContext(ctx, network, address)
			},
		},
	}

	response, err := client.Get(url)

	if err != nil {
		return ""
	}

	defer response.Body.Close()

	data, err := io.ReadAll(io.LimitReader(response.Body, 64))

	if err != nil || response.StatusCode != http.StatusOK {
		return ""
	}

	ip := net.ParseIP(strings.TrimSpace(string(data)))

	if ip == nil {
		return ""
	}

	return ip.String()
}

func handlePostSetupComplete(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code     string        `json:"code"`
		Database setupDatabase `json:"database"`
		Admin    setupAdmin    `json:"admin"`
		Server   setupServer   `json:"server"`
	}

	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	setupMutex.Lock()

	defer setupMutex.Unlock()

	if !checkSetupCode(w, r, body.Code) {
		return
	}

	firstName, lastName := strings.TrimSpace(body.Admin.FirstName), strings.TrimSpace(body.Admin.LastName)

	if err := validateName(firstName, lastName); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	username := strings.ToLower(strings.TrimSpace(body.Admin.Username))

	if !usernamePattern.MatchString(username) {
		writeError(w, http.StatusBadRequest, "The username must be 3 to 32 letters, digits, dots, dashes or underscores")

		return
	}

	if err := validatePassword(body.Admin.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	hostname, err := NormalizeDomain(body.Server.Hostname)

	if err != nil {
		writeError(w, http.StatusBadRequest, "Enter a valid hostname, such as mail.example.com")

		return
	}

	ipv4 := net.ParseIP(strings.TrimSpace(body.Server.PublicIPv4))

	if ipv4 == nil || ipv4.To4() == nil {
		writeError(w, http.StatusBadRequest, "Enter the server's public IPv4 address")

		return
	}

	ipv6 := ""

	if value := strings.TrimSpace(body.Server.PublicIPv6); len(value) > 0 {
		parsed := net.ParseIP(value)

		if parsed == nil || parsed.To4() != nil {
			writeError(w, http.StatusBadRequest, "Enter a valid public IPv6 address, or leave it empty")

			return
		}

		ipv6 = parsed.String()
	}

	acmeEmail := ""

	if value := strings.TrimSpace(body.Server.ACMEEmail); len(value) > 0 {
		if acmeEmail, err = NormalizeAddress(value); err != nil {
			writeError(w, http.StatusBadRequest, "Enter a valid email address for certificate notices, or leave it empty")

			return
		}
	}

	if message := validateSetupDatabase(body.Database); len(message) > 0 {
		writeError(w, http.StatusBadRequest, message)

		return
	}

	if err = db.Connect(body.Database.URI, body.Database.Name); err != nil {
		writeError(w, http.StatusBadRequest, "Could not connect to MongoDB: "+err.Error())

		return
	}

	// Before anything is stored, so a new database is recognized as one; an existing database is brought up to date
	if err = db.Migrate(version); err != nil {
		writeError(w, http.StatusBadRequest, "Could not migrate the database: "+err.Error())

		return
	}

	existing, err := db.FindOneUser(bson.M{"username": username})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if existing != nil {
		writeError(w, http.StatusBadRequest, "This database already has an administrator with that username. Choose another username, or another database.")

		return
	}

	err = config.Save(configFile(), func(c *config.Config) {
		c.Hostname = hostname
		c.PublicIPv4 = ipv4.String()
		c.PublicIPv6 = ipv6
		c.Database.URI = body.Database.URI
		c.Database.Name = body.Database.Name
		c.ACME.Email = acmeEmail
	})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	confMutex.Lock()
	err = conf.ReadFile(configFile())
	confMutex.Unlock()

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	password, err := hashPassword(body.Admin.Password)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	now := time.Now()
	user := &database.UserDocument{
		ID:        database.NewID(),
		FirstName: firstName,
		LastName:  lastName,
		Username:  username,
		Password:  password,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err = db.InsertOne(database.CollectionUsers, user); err != nil {
		writeInternalServerError(w, err)

		return
	}

	if err = startServer(); err != nil {
		writeInternalServerError(w, err)

		return
	}

	setupCode = ""
	os.Remove(setupCodeFile())

	slog.Info("Mailstead is set up and running", slog.String("hostname", hostname))

	if err = startSession(w, r, database.SessionKindUser, user.ID); err != nil {
		writeInternalServerError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
