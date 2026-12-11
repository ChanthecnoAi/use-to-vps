package store

import (
	"errors"
	"testing"
)

func TestCreatePersistAndReload(t *testing.T) {
	dir := t.TempDir()

	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	p, err := s.Create("web-app", "demo")
	if err != nil {
		t.Fatal(err)
	}
	if p.HostPort != minHostPort || p.Port != 3000 {
		t.Fatalf("port tidak sesuai: %+v", p)
	}

	if _, err := s.Create("web-app", ""); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("seharusnya ErrNameTaken, dapat %v", err)
	}
	for _, bad := range []string{"", "a b", "../x", "a/b"} {
		if _, err := s.Create(bad, ""); !errors.Is(err, ErrInvalidName) {
			t.Fatalf("nama %q seharusnya ditolak, dapat %v", bad, err)
		}
	}

	second, err := s.Create("api", "")
	if err != nil {
		t.Fatal(err)
	}
	if second.HostPort != minHostPort+1 {
		t.Fatalf("host port kedua = %d", second.HostPort)
	}

	if err := s.SetInstallationID(42); err != nil {
		t.Fatal(err)
	}

	reloaded, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.InstallationID() != 42 || len(reloaded.List()) != 2 {
		t.Fatalf("data tidak bertahan setelah reload")
	}
}

func TestInterruptedDeployMarkedFailed(t *testing.T) {
	dir := t.TempDir()

	s, _ := Open(dir)
	p, _ := s.Create("app", "")
	_, err := s.Update(p.ID, func(p *Project) error {
		p.Deployment = &Deployment{ID: "aaaaaaaa", Status: StatusBuilding}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	reloaded, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := reloaded.Get(p.ID)
	if got.Deployment.Status != StatusFailed || got.Deployment.FinishedAt == nil {
		t.Fatalf("deploy terhenti seharusnya failed: %+v", got.Deployment)
	}
}

func TestUpdateErrorKeepsOldValueAndDelete(t *testing.T) {
	s, _ := Open(t.TempDir())
	p, _ := s.Create("app", "")

	boom := errors.New("boom")
	if _, err := s.Update(p.ID, func(p *Project) error { p.Branch = "x"; return boom }); !errors.Is(err, boom) {
		t.Fatalf("dapat %v", err)
	}
	got, _ := s.Get(p.ID)
	if got.Branch != "" {
		t.Fatal("perubahan seharusnya dibatalkan")
	}

	if err := s.Delete(p.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(p.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("dapat %v", err)
	}
}
