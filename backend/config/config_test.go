package config

import "testing"

func setRequired(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "s")
}

func TestLoad_HistoryDaysDefaults(t *testing.T) {
	cases := []struct {
		name, val string
		set       bool
		want      int
	}{
		{"unset", "", false, 7},
		{"zero", "0", true, 7},
		{"negative", "-3", true, 7},
		{"garbage", "abc", true, 7},
		{"valid", "14", true, 14},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setRequired(t)
			if tc.set {
				t.Setenv("HISTORY_DAYS", tc.val)
			} else {
				t.Setenv("HISTORY_DAYS", "")
			}
			cfg, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if cfg.HistoryDays != tc.want {
				t.Fatalf("got %d want %d", cfg.HistoryDays, tc.want)
			}
		})
	}
}

func TestLoad_RequiresSecrets(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "s")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for missing DATABASE_URL")
	}
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for missing JWT_SECRET")
	}
}

func TestLoad_Defaults(t *testing.T) {
	setRequired(t)
	for _, k := range []string{"PORT", "SKILLS_FILE", "COOKIE_SECURE", "CORS_ORIGIN"} {
		t.Setenv(k, "")
	}
	cfg, _ := Load()
	if cfg.Port != "8080" || cfg.SkillsFile != "config/skills.yaml" || cfg.CookieSecure {
		t.Fatalf("bad defaults: %+v", cfg)
	}
	if cfg.CORSOrigin != "http://localhost:3000" {
		t.Fatalf("CORSOrigin default: %q", cfg.CORSOrigin)
	}
}

func TestLoad_MaxPhotoMB(t *testing.T) {
	cases := []struct {
		val  string
		want int
	}{
		{"", 2 << 20}, {"0", 2 << 20}, {"-1", 2 << 20}, {"abc", 2 << 20}, {"5", 5 << 20},
	}
	for _, tc := range cases {
		t.Run(tc.val, func(t *testing.T) {
			setRequired(t)
			t.Setenv("MAX_PHOTO_MB", tc.val)
			cfg, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if cfg.MaxPhotoBytes != tc.want {
				t.Fatalf("got %d want %d", cfg.MaxPhotoBytes, tc.want)
			}
		})
	}
}
