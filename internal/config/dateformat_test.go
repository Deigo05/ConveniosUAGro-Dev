package config

import "testing"

func TestDateFormatDefaultsAndValidation(t *testing.T) {
	cfg := Default()
	if cfg.DateFormat != DateFormatDMY {
		t.Fatalf("formato inicial = %q", cfg.DateFormat)
	}
	path := t.TempDir() + "/settings.json"
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil || loaded.DateFormat != DateFormatDMY {
		t.Fatalf("cargado = %q, %v", loaded.DateFormat, err)
	}
	if err := loaded.Apply(SaveInput{DateFormat: "otro"}); err == nil {
		t.Fatal("un formato desconocido debe rechazarse")
	}
	if err := loaded.Apply(SaveInput{DateFormat: DateFormatYMD}); err != nil || loaded.DateFormat != DateFormatYMD {
		t.Fatalf("apply = %q, %v", loaded.DateFormat, err)
	}
	out := loaded
	if out.ToView().DateFormat != DateFormatYMD {
		t.Fatalf("view = %q", out.ToView().DateFormat)
	}
}
