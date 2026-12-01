package auth

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"

	"lastro/internal/domain"
)

// ErrDirectoryUnavailable means the directory could not be reached or
// rejected the service account; the user's password was never checked.
var ErrDirectoryUnavailable = errors.New("servidor de diretório indisponível")

// Directory verifies corporate credentials (Active Directory, OpenLDAP...).
type Directory interface {
	Authenticate(ctx context.Context, username, password string) (domain.ExternalIdentity, error)
}

type LDAPConfig struct {
	URL          string // ldap://dc01.empresa.local:389 or ldaps://...:636
	BindDN       string // service account used only to look the user up
	BindPassword string
	BaseDN       string        // where to search, e.g. DC=empresa,DC=local
	UserFilter   string        // %s is replaced by the escaped username
	EmailDomain  string        // fallback when the entry has no mail attribute
	Timeout      time.Duration // per network operation

	// UserBind enables direct bind: "%s@empresa.local" (UPN) or
	// "EMPRESA\\%s". The password is checked by binding as the user, with
	// no lookup first. The search, when it works, only fills in name and
	// e-mail. Leave empty to use "search then bind" with the service account.
	UserBind string
}

// LDAPDirectory supports the two usual ways to check corporate passwords:
//
// Direct bind (UserBind set), the common choice for Active Directory:
// bind as "user@domain" with the typed password, then optionally look the
// entry up to get display name and e-mail.
//
// Search then bind (UserBind empty), for directories that need a DN:
// bind as the service account, find exactly one entry for the username,
// then bind as that entry with the typed password.
type LDAPDirectory struct {
	cfg LDAPConfig
}

func NewLDAPDirectory(cfg LDAPConfig) *LDAPDirectory {
	if cfg.UserFilter == "" {
		cfg.UserFilter = "(sAMAccountName=%s)"
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 5 * time.Second
	}
	return &LDAPDirectory{cfg: cfg}
}

var ldapAttributes = []string{"mail", "userPrincipalName", "displayName", "cn", "givenName", "sn", "objectGUID"}

func (d *LDAPDirectory) Authenticate(_ context.Context, username, password string) (domain.ExternalIdentity, error) {
	username = normalizeUsername(username)
	// An empty password turns into an anonymous bind, which most servers
	// accept. Never let that count as a successful login.
	if username == "" || password == "" {
		return domain.ExternalIdentity{}, domain.ErrInvalidCredentials
	}

	conn, err := ldap.DialURL(d.cfg.URL, ldap.DialWithDialer(&net.Dialer{Timeout: d.cfg.Timeout}))
	if err != nil {
		return domain.ExternalIdentity{}, fmt.Errorf("%w: %v", ErrDirectoryUnavailable, err)
	}
	defer conn.Close()
	conn.SetTimeout(d.cfg.Timeout)

	if d.cfg.UserBind != "" {
		return d.directBind(conn, username, password)
	}
	return d.searchThenBind(conn, username, password)
}

func (d *LDAPDirectory) directBind(conn *ldap.Conn, username, password string) (domain.ExternalIdentity, error) {
	bindName := strings.ReplaceAll(d.cfg.UserBind, "%s", username)
	if err := userBind(conn, bindName, password); err != nil {
		return domain.ExternalIdentity{}, err
	}

	// Password is valid. Try to read display name and e-mail; if the
	// directory does not answer the lookup, fall back to the login name.
	attrs := entryAttrs{}
	if d.cfg.BindDN != "" {
		if err := conn.Bind(d.cfg.BindDN, d.cfg.BindPassword); err != nil {
			slog.Debug("ldap service bind for attributes failed", "err", err)
		}
	}
	if entry, err := d.lookup(conn, username); err == nil {
		attrs = attrsOf(entry)
	} else {
		slog.Debug("ldap attribute lookup skipped", "user", username, "reason", err)
	}
	if attrs.upn == "" && strings.Contains(bindName, "@") {
		attrs.upn = bindName
	}
	return identityFromEntry(username, d.cfg.EmailDomain, attrs), nil
}

func (d *LDAPDirectory) searchThenBind(conn *ldap.Conn, username, password string) (domain.ExternalIdentity, error) {
	if d.cfg.BindDN != "" {
		if err := conn.Bind(d.cfg.BindDN, d.cfg.BindPassword); err != nil {
			return domain.ExternalIdentity{}, fmt.Errorf("%w: service bind: %v", ErrDirectoryUnavailable, err)
		}
	}
	entry, err := d.lookup(conn, username)
	if errors.Is(err, errNotUnique) {
		return domain.ExternalIdentity{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return domain.ExternalIdentity{}, err
	}
	if err := userBind(conn, entry.DN, password); err != nil {
		return domain.ExternalIdentity{}, err
	}
	return identityFromEntry(username, d.cfg.EmailDomain, attrsOf(entry)), nil
}

var errNotUnique = errors.New("username did not match exactly one entry")

// lookup finds the user's entry. No size limit on purpose: some servers
// apply the limit before the filter, which hides the user.
func (d *LDAPDirectory) lookup(conn *ldap.Conn, username string) (*ldap.Entry, error) {
	filter := strings.ReplaceAll(d.cfg.UserFilter, "%s", ldap.EscapeFilter(username))
	res, err := conn.Search(ldap.NewSearchRequest(
		d.cfg.BaseDN, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases,
		0, int(d.cfg.Timeout.Seconds()), false, filter, ldapAttributes, nil,
	))
	if err != nil {
		return nil, fmt.Errorf("%w: search: %v", ErrDirectoryUnavailable, err)
	}
	if len(res.Entries) != 1 {
		slog.Debug("ldap user lookup", "base_dn", d.cfg.BaseDN, "filter", filter, "entries", len(res.Entries))
		return nil, errNotUnique
	}
	return res.Entries[0], nil
}

func userBind(conn *ldap.Conn, name, password string) error {
	err := conn.Bind(name, password)
	switch {
	case err == nil:
		return nil
	case ldap.IsErrorWithCode(err, ldap.LDAPResultInvalidCredentials):
		return domain.ErrInvalidCredentials
	default:
		return fmt.Errorf("%w: user bind: %v", ErrDirectoryUnavailable, err)
	}
}

func attrsOf(e *ldap.Entry) entryAttrs {
	return entryAttrs{
		guid:        e.GetRawAttributeValue("objectGUID"),
		mail:        e.GetAttributeValue("mail"),
		upn:         e.GetAttributeValue("userPrincipalName"),
		displayName: e.GetAttributeValue("displayName"),
		cn:          e.GetAttributeValue("cn"),
		givenName:   e.GetAttributeValue("givenName"),
		sn:          e.GetAttributeValue("sn"),
	}
}

// normalizeUsername accepts "maria", "EMPRESA\maria" and "maria@empresa.local".
func normalizeUsername(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, `\`); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.Index(s, "@"); i >= 0 {
		s = s[:i]
	}
	return strings.ToLower(s)
}

type entryAttrs struct {
	guid                                      []byte
	mail, upn, displayName, cn, givenName, sn string
}

func identityFromEntry(username, emailDomain string, a entryAttrs) domain.ExternalIdentity {
	// objectGUID never changes, even if the account is renamed or moved to
	// another OU. Servers without it fall back to the login name.
	externalID := "uid:" + username
	if len(a.guid) > 0 {
		externalID = "guid:" + hex.EncodeToString(a.guid)
	}

	name := strings.TrimSpace(a.displayName)
	if name == "" {
		name = strings.TrimSpace(a.givenName + " " + a.sn)
	}
	if name == "" && a.cn != username {
		name = a.cn
	}
	if name == "" {
		name = nameFromLogin(username)
	}

	email := strings.ToLower(strings.TrimSpace(a.mail))
	if email == "" && strings.Contains(a.upn, "@") {
		email = strings.ToLower(a.upn)
	}
	if email == "" {
		domainPart := emailDomain
		if domainPart == "" {
			domainPart = "diretorio.local"
		}
		email = username + "@" + domainPart
	}

	return domain.ExternalIdentity{Provider: domain.ProviderLDAP, ExternalID: externalID, Name: name, Email: email}
}

// nameFromLogin turns "ana.souza" or "ana_souza" into "Ana Souza".
func nameFromLogin(login string) string {
	parts := strings.FieldsFunc(login, func(r rune) bool { return r == '.' || r == '_' || r == '-' })
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	if len(parts) == 0 {
		return login
	}
	return strings.Join(parts, " ")
}
