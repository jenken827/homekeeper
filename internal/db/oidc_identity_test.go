package db

import "testing"

func TestOIDCIdentityIndexAllowsMultipleUsersPerIssuer(t *testing.T) {
	setupVerifyDB(t)

	// 模拟旧版本把 (user_id, issuer) 复合唯一索引误建成仅 issuer 唯一的索引。
	if err := db.Migrator().DropIndex(&OIDCIdentity{}, oidcIdentityUserIssuerIndex); err != nil {
		t.Fatalf("drop current index: %v", err)
	}
	if err := db.Exec("CREATE UNIQUE INDEX " + oidcIdentityUserIssuerIndex + " ON user_oidc_identities(issuer)").Error; err != nil {
		t.Fatalf("create legacy index: %v", err)
	}
	if err := ensureOIDCIdentityUserIssuerIndex(); err != nil {
		t.Fatalf("migrate OIDC identity index: %v", err)
	}

	const issuer = "https://issuer.example/application/o/app"
	if err := OIDCIdentityCreate(&OIDCIdentity{UserId: "1", Issuer: issuer, Subject: "subject-1"}); err != nil {
		t.Fatalf("create first identity: %v", err)
	}
	if err := OIDCIdentityCreate(&OIDCIdentity{UserId: "3", Issuer: issuer, Subject: "subject-2"}); err != nil {
		t.Fatalf("create second identity for same issuer: %v", err)
	}
	if err := OIDCIdentityCreate(&OIDCIdentity{UserId: "1", Issuer: issuer, Subject: "subject-3"}); err == nil {
		t.Fatal("same local user must not bind two subjects under one issuer")
	}
}
