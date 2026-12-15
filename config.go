// Package sqlserver provides explicit SQL Server pools and transaction helpers.
package sqlserver

import (
	"crypto/tls"
	"errors"
	"net"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/microsoft/go-mssqldb/msdsn"
)

var ErrConfig = errors.New("sqlserver: invalid configuration")
var hostPattern = regexp.MustCompile("^[a-zA-Z0-9._-]+$")

type Config struct {
	Host, Database, User, Password, Application string
	Port                                        int
	ConnectTimeout, QueryTimeout, MaxLifetime   time.Duration
	MaxOpen, MaxIdle                            int
	ReadOnlyIntent                              bool
	// UnsafeTrustServerCertificate disables identity verification for local development only.
	UnsafeTrustServerCertificate bool
}

func (Config) String() string     { return "sqlserver.Config{redacted}" }
func (c Config) GoString() string { return c.String() }

// FromEnv accepts a restricted URL with a single database query parameter.
func FromEnv() (Config, error) {
	u, err := url.Parse(os.Getenv("SQLSERVER_URL"))
	if err != nil || u.Scheme != "sqlserver" || u.User == nil || u.Path != "" || u.Fragment != "" || strings.HasSuffix(u.Host, ":") {
		return Config{}, ErrConfig
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(q) != 1 || len(q["database"]) != 1 {
		return Config{}, ErrConfig
	}
	c := Config{Host: u.Hostname(), Database: q.Get("database"), User: u.User.Username(), Application: os.Getenv("SQLSERVER_APP_NAME")}
	c.Password, _ = u.User.Password()
	if u.Port() != "" {
		c.Port, err = strconv.Atoi(u.Port())
		if err != nil || c.Port == 0 {
			return Config{}, ErrConfig
		}
	}
	for k, p := range map[string]*int{"MAX_OPEN": &c.MaxOpen, "MAX_IDLE": &c.MaxIdle} {
		if v, ok := os.LookupEnv("SQLSERVER_" + k); ok {
			*p, err = strconv.Atoi(v)
			if err != nil {
				return Config{}, ErrConfig
			}
		}
	}
	for k, p := range map[string]*time.Duration{"CONNECT_TIMEOUT": &c.ConnectTimeout, "QUERY_TIMEOUT": &c.QueryTimeout, "MAX_LIFETIME": &c.MaxLifetime} {
		if v, ok := os.LookupEnv("SQLSERVER_" + k); ok {
			*p, err = time.ParseDuration(v)
			if err != nil || *p <= 0 {
				return Config{}, ErrConfig
			}
		}
	}
	for k, p := range map[string]*bool{"READ_ONLY_INTENT": &c.ReadOnlyIntent, "UNSAFE_TRUST_SERVER_CERTIFICATE": &c.UnsafeTrustServerCertificate} {
		if v, ok := os.LookupEnv("SQLSERVER_" + k); ok {
			*p, err = strconv.ParseBool(v)
			if err != nil {
				return Config{}, ErrConfig
			}
		}
	}
	return c.normalize()
}

func (c Config) normalize() (Config, error) {
	if c.Port == 0 {
		c.Port = 1433
	}
	if c.MaxOpen == 0 {
		c.MaxOpen = 10
	}
	if c.MaxIdle == 0 {
		c.MaxIdle = min(2, c.MaxOpen)
	}
	if c.ConnectTimeout == 0 {
		c.ConnectTimeout = 10 * time.Second
	}
	if c.QueryTimeout == 0 {
		c.QueryTimeout = 30 * time.Second
	}
	if c.MaxLifetime == 0 {
		c.MaxLifetime = 30 * time.Minute
	}
	if c.Application == "" {
		c.Application = "laravel-go-sqlserver"
	}
	if (!hostPattern.MatchString(c.Host) && net.ParseIP(c.Host) == nil) || c.Port < 1 || c.Port > 65535 || c.MaxIdle < 0 || c.MaxOpen < 1 || c.MaxIdle > c.MaxOpen || c.ConnectTimeout < 0 || c.QueryTimeout < 0 || c.MaxLifetime < 0 {
		return Config{}, ErrConfig
	}
	for _, v := range []string{c.Database, c.User, c.Password, c.Application} {
		if strings.TrimSpace(v) == "" || strings.ContainsRune(v, 0) {
			return Config{}, ErrConfig
		}
	}
	if strings.Contains(c.User, "\\") {
		return Config{}, ErrConfig
	}
	return c, nil
}

func (c Config) params() (msdsn.Config, error) {
	u := url.URL{Scheme: "sqlserver", Host: net.JoinHostPort(c.Host, strconv.Itoa(c.Port)), RawQuery: url.Values{"encrypt": {"true"}, "TrustServerCertificate": {strconv.FormatBool(c.UnsafeTrustServerCertificate)}}.Encode()}
	p, err := msdsn.Parse(u.String())
	if err != nil || p.TLSConfig == nil || p.Encryption != msdsn.EncryptionRequired {
		return msdsn.Config{}, ErrConfig
	}
	p.User, p.Password, p.Database, p.AppName = c.User, c.Password, c.Database, c.Application
	p.ReadOnlyIntent, p.DialTimeout = c.ReadOnlyIntent, c.ConnectTimeout
	p.TLSConfig.MinVersion = tls.VersionTLS12
	p.TLSConfig.ServerName = c.Host
	p.HostInCertificateProvided = true
	return p, nil
}
