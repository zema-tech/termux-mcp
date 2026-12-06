package security

import "testing"

func TestForbiddenSecretPath(t *testing.T) {
	cases := []string{
		"/data/.env",
		"/home/u/.ssh/id_rsa",
		"/x/credentials.json",
		"/x/key.pem",
		"/x/service-account.json",
	}
	for _, p := range cases {
		if err := ForbiddenSecretPath(p); err == nil {
			t.Fatalf("expected deny for %s", p)
		}
	}
	if err := ForbiddenSecretPath("/home/u/notes.txt"); err != nil {
		t.Fatalf("unexpected deny: %v", err)
	}
	if err := ForbiddenSecretPath("/home/u/.ssh/id_rsa.pub"); err != nil {
		t.Fatalf("pub key should be allowed: %v", err)
	}
}

func TestRedactText(t *testing.T) {
	in := "token=sk-abcdefghijklmnopqrstuvwxyz123456 and ok"
	out, found := RedactText(in)
	if !found {
		t.Fatal("expected find")
	}
	if out == in {
		t.Fatal("expected redaction")
	}
}
