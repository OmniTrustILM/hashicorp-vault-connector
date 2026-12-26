package db

import (
	"bytes"
	"database/sql"
	stdlog "log"
	"strings"
	"testing"
	"time"

	"github.com/OmniTrustILM/hashicorp-vault-connector/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestFailedStatementIsLoggedWithoutItsValues(t *testing.T) {
	conn, err := sql.Open("postgres", "host=127.0.0.1 port=1 sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	var out bytes.Buffer
	config := gormConfig("hvault", stdlog.New(&out, "", 0))
	config.DisableAutomaticPing = true
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: conn}), config)
	if err != nil {
		t.Fatal(err)
	}

	err = db.Session(&gorm.Session{SkipDefaultTransaction: true}).Create(&AuthorityInstance{Name: "vault", RoleId: "test-role-id", RoleSecret: "test-role-secret"}).Error
	if err == nil {
		t.Fatal("expected the statement to fail without a database")
	}

	logged := out.String()
	if !strings.Contains(logged, "INSERT INTO") {
		t.Fatalf("the failed statement is not logged: %q", logged)
	}
	for _, value := range []string{"test-role-id", "test-role-secret"} {
		if strings.Contains(logged, value) {
			t.Errorf("the log contains %q: %q", value, logged)
		}
	}
}

func TestConnectionConfigTakesAnyPassword(t *testing.T) {
	for _, password := range []string{"simple", "with space", `quote'and\backslash`, "a=b timezone=UTC", ""} {
		parsed, err := connectionConfig(databaseConfig(password, "connect_timeout=10"))
		if err != nil {
			t.Fatalf("password %q: %v", password, err)
		}
		if parsed.Password != password || parsed.User != "hvault" || parsed.Host != "db" || parsed.ConnectTimeout != 10*time.Second {
			t.Errorf("password %q: got user %q, password %q, host %q, timeout %s", password, parsed.User, parsed.Password, parsed.Host, parsed.ConnectTimeout)
		}
	}
}

func TestConnectionConfigErrorHasNoPassword(t *testing.T) {
	_, err := connectionConfig(databaseConfig("test secret", "connect_timeout=invalid"))
	if err == nil {
		t.Fatal("expected an error for an invalid parameter")
	}
	if strings.Contains(err.Error(), "secret") {
		t.Errorf("the error contains the password: %v", err)
	}
}

func databaseConfig(password, props string) config.Config {
	var c config.Config
	c.Database.Username, c.Database.Password = "hvault", password
	c.Database.Host, c.Database.Port, c.Database.Name = "db", "5432", "hvault"
	c.Database.SslMode, c.Database.Props = "disable", props
	return c
}
