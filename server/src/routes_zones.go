package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"main/src/database"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// zoneFields are a zone's settings as a request gives them
type zoneFields struct {
	Name     string `json:"name"`
	Hostname string `json:"hostname"`
	IPv4     string `json:"ipv4"`
	IPv6     string `json:"ipv6"`
}

// zoneAddress is one of a zone's addresses, with whether it is ready to send from: assigned to this server, so email
// can leave from it, and with reverse DNS (PTR) pointing back to the hostname the zone greets mail servers as
type zoneAddress struct {
	Address    string   `json:"address"`
	Local      bool     `json:"local"`
	ReverseDNS []string `json:"reverse_dns"`
	Matches    bool     `json:"matches"`
}

// zoneResponse is a zone with how many mailboxes send from it and the state of its addresses
type zoneResponse struct {
	*database.ZoneDocument
	Mailboxes int64         `json:"mailboxes"`
	Addresses []zoneAddress `json:"addresses"`
}

// validateZone checks and normalizes a zone's settings, returning an error for whoever made the request
func validateZone(fields *zoneFields) error {
	fields.Name = strings.TrimSpace(fields.Name)

	if len(fields.Name) < 1 || utf8.RuneCountInString(fields.Name) > 50 {
		return userError("Give the zone a name of up to 50 characters, such as Marketing")
	}

	hostname, err := NormalizeDomain(fields.Hostname)

	if err != nil {
		return userError("Enter the hostname the zone greets other mail servers as, such as mta2.example.com")
	}

	fields.Hostname = hostname

	ipv4 := net.ParseIP(strings.TrimSpace(fields.IPv4))

	if ipv4 == nil || ipv4.To4() == nil || !ipv4.IsGlobalUnicast() {
		return userError("Enter the IPv4 address the zone sends from")
	}

	fields.IPv4 = ipv4.String()

	if value := strings.TrimSpace(fields.IPv6); len(value) > 0 {
		ipv6 := net.ParseIP(value)

		if ipv6 == nil || ipv6.To4() != nil || !ipv6.IsGlobalUnicast() {
			return userError("Enter a valid IPv6 address, or leave it empty")
		}

		fields.IPv6 = ipv6.String()
	} else {
		fields.IPv6 = ""
	}

	return nil
}

// zoneNameTaken reports whether another zone of a domain has a name, ignoring case. Names tell zones apart where
// mailboxes are given one, so each domain's are unique.
func zoneNameTaken(domainID, zoneID, name string) (bool, error) {
	zones, err := db.FindManyZones(bson.M{"domainID": domainID})

	if err != nil {
		return false, err
	}

	return slices.ContainsFunc(zones, func(zone *database.ZoneDocument) bool {
		return zone.ID != zoneID && strings.EqualFold(zone.Name, name)
	}), nil
}

// localAddresses are the addresses of this machine's network interfaces, the only ones email can leave from
func localAddresses() map[string]bool {
	result := make(map[string]bool)
	addresses, err := net.InterfaceAddrs()

	if err != nil {
		return result
	}

	for _, address := range addresses {
		if prefix, ok := address.(*net.IPNet); ok {
			result[prefix.IP.String()] = true
		}
	}

	return result
}

// checkZoneAddresses looks up the reverse DNS of a zone's addresses and whether this server has them
func checkZoneAddresses(ctx context.Context, zone *database.ZoneDocument, local map[string]bool) []zoneAddress {
	result := make([]zoneAddress, 0, 2)

	for _, address := range []string{zone.IPv4, zone.IPv6} {
		if len(address) < 1 {
			continue
		}

		names, _ := resolver.LookupAddr(ctx, address)
		reverse := make([]string, len(names))

		for i, name := range names {
			reverse[i] = strings.ToLower(strings.TrimSuffix(name, "."))
		}

		result = append(result, zoneAddress{Address: address, Local: local[address], ReverseDNS: reverse, Matches: slices.Contains(reverse, zone.Hostname)})
	}

	return result
}

// handleGetZones lists a domain's zones, and what its mailboxes without one send from: the server's own addresses
func handleGetZones(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	zones, err := db.FindManyZones(bson.M{"domainID": domain.ID}, options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	var counts []struct {
		ZoneID    *string `bson:"_id"`
		Mailboxes int64   `bson:"mailboxes"`
	}

	err = db.Aggregate(database.CollectionMailboxes, bson.A{
		bson.M{"$match": bson.M{"domainID": domain.ID}},
		bson.M{"$group": bson.M{"_id": "$zoneID", "mailboxes": bson.M{"$sum": 1}}},
	}, &counts)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	byZone := make(map[string]int64, len(counts))

	for _, count := range counts {
		if count.ZoneID != nil {
			byZone[*count.ZoneID] = count.Mailboxes
		} else {
			byZone[""] += count.Mailboxes
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)

	defer cancel()

	local := localAddresses()
	result := make([]zoneResponse, len(zones))

	for i, zone := range zones {
		result[i] = zoneResponse{ZoneDocument: zone, Mailboxes: byZone[zone.ID], Addresses: checkZoneAddresses(ctx, zone, local)}
	}

	c := currentConfig()

	writeJSON(w, http.StatusOK, map[string]any{
		"server": map[string]any{"hostname": c.Hostname, "ipv4": c.PublicIPv4, "ipv6": c.PublicIPv6, "mailboxes": byZone[""]},
		"zones":  result,
	})
}

func handlePostZones(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	domain := findDomain(w, r)

	if domain == nil {
		return
	}

	var fields zoneFields

	if err := readJSON(r, &fields); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if err := validateZone(&fields); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	taken, err := zoneNameTaken(domain.ID, "", fields.Name)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if taken {
		writeError(w, http.StatusConflict, "This domain already has a zone named "+fields.Name)

		return
	}

	now := time.Now()

	zone := &database.ZoneDocument{
		ID:        database.NewID(),
		DomainID:  domain.ID,
		Name:      fields.Name,
		Hostname:  fields.Hostname,
		IPv4:      fields.IPv4,
		IPv6:      fields.IPv6,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err = db.InsertOne(database.CollectionZones, zone); err != nil {
		writeInternalServerError(w, err)

		return
	}

	go recheckDomain(domain.ID)

	writeJSON(w, http.StatusCreated, zone)
}

// handlePatchZone changes all of a zone's settings at once
func handlePatchZone(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	zone, err := db.FindOneZone(bson.M{"_id": r.PathValue("id")})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if zone == nil {
		writeError(w, http.StatusNotFound, "That zone does not exist")

		return
	}

	var fields zoneFields

	if err = readJSON(r, &fields); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	if err = validateZone(&fields); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	taken, err := zoneNameTaken(zone.DomainID, zone.ID, fields.Name)

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if taken {
		writeError(w, http.StatusConflict, "This domain already has a zone named "+fields.Name)

		return
	}

	zone.Name, zone.Hostname, zone.IPv4, zone.IPv6, zone.UpdatedAt = fields.Name, fields.Hostname, fields.IPv4, fields.IPv6, time.Now()

	update := bson.M{"name": zone.Name, "hostname": zone.Hostname, "ipv4": zone.IPv4, "ipv6": zone.IPv6, "updatedAt": zone.UpdatedAt}

	if _, err = db.UpdateOne(database.CollectionZones, bson.M{"_id": zone.ID}, bson.M{"$set": update}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	go recheckDomain(zone.DomainID)

	writeJSON(w, http.StatusOK, zone)
}

// handleDeleteZone deletes a zone. Its mailboxes, and email of theirs still queued, send from the server's own
// addresses from then on.
func handleDeleteZone(w http.ResponseWriter, r *http.Request, user *database.UserDocument) {
	zone, err := db.FindOneZone(bson.M{"_id": r.PathValue("id")})

	if err != nil {
		writeInternalServerError(w, err)

		return
	}

	if zone == nil {
		writeError(w, http.StatusNotFound, "That zone does not exist")

		return
	}

	if err = db.UpdateMany(database.CollectionMailboxes, bson.M{"domainID": zone.DomainID, "zoneID": zone.ID}, bson.M{"$set": bson.M{"zoneID": nil}}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	if _, err = db.DeleteOne(database.CollectionZones, bson.M{"_id": zone.ID}); err != nil {
		writeInternalServerError(w, err)

		return
	}

	go recheckDomain(zone.DomainID)

	w.WriteHeader(http.StatusNoContent)
}

// recheckDomain checks a domain's DNS records again after its zones change, as they change the records it needs
func recheckDomain(domainID string) {
	domain, err := db.FindOneDomain(bson.M{"_id": domainID})

	if err == nil && domain != nil {
		_, err = verifyDomain(domain)
	}

	if err != nil {
		slog.Warn("Could not check a domain's DNS records", slog.String("domain", domainID), slog.String("error", err.Error()))
	}
}

// mailboxZoneID checks the zone a mailbox is given (empty for none) is one of its domain's, returning the ID to store
// and whether the zone exists
func mailboxZoneID(domainID, zoneID string) (*string, bool, error) {
	if len(zoneID) < 1 {
		return nil, true, nil
	}

	zone, err := db.FindOneZone(bson.M{"_id": zoneID, "domainID": domainID})

	if err != nil || zone == nil {
		return nil, false, err
	}

	return &zone.ID, true, nil
}
