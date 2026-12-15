package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"gregal/internal/llm"
)

// Shared with internal/web/app/local-profile.js. A connection file is
// declarative. It cannot supply credentials, role policies or a project.
const localProfileFormat = "gregal-local-v1"

type LocalProfile struct {
	Format     string `json:"format"`
	Service    string `json:"service"`
	URL        string `json:"url"`
	Model      string `json:"model"`
	ImageModel string `json:"image_model,omitempty"`
}

func localID(id string) bool {
	return id != "" && len(id) <= 256 && utf8.ValidString(id) && strings.TrimSpace(id) == id && strings.IndexFunc(id, func(r rune) bool {
		return r == utf8.RuneError || unicode.IsControl(r) || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069)
	}) < 0
}

var errLocalProfile = errors.New("invalid or unsupported Gregal local connection file")

func ReadLocalProfile(path string) (LocalProfile, error) {
	var p LocalProfile
	info, err := os.Stat(path)
	if err != nil {
		return p, err
	}
	if !info.Mode().IsRegular() || info.Size() > 4096 {
		return p, errLocalProfile
	}
	f, err := os.Open(path)
	if err != nil {
		return p, err
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil || len(raw) > 4096 || !utf8.Valid(raw) {
		return p, errLocalProfile
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, e := dec.Token(); e != nil || tok != json.Delim('{') {
		return p, errLocalProfile
	}
	names := map[string]*string{"format": &p.Format, "service": &p.Service, "url": &p.URL, "model": &p.Model, "image_model": &p.ImageModel}
	for dec.More() {
		key, e := dec.Token()
		name, ok := key.(string)
		if e != nil || !ok || names[name] == nil {
			return LocalProfile{}, errLocalProfile
		}
		field, e := dec.Token()
		value, ok := field.(string)
		if e != nil || !ok {
			return LocalProfile{}, errLocalProfile
		}
		*names[name] = value
		delete(names, name)
	}
	if end, e := dec.Token(); e != nil || end != json.Delim('}') || dec.Decode(new(any)) != io.EOF {
		return LocalProfile{}, errLocalProfile
	}
	if p.Format != localProfileFormat || p.URL == "" || strings.TrimSpace(p.URL) != p.URL || len(p.URL) > 300 || !localID(p.Model) || p.ImageModel != "" && !localID(p.ImageModel) {
		return LocalProfile{}, errLocalProfile
	}
	target, e := localAddress(p.Service, p.URL)
	if e != nil {
		return LocalProfile{}, errLocalProfile
	}
	p.URL = target.URL
	return p, nil
}

func (p LocalSetup) Profile(model, image string) (LocalProfile, error) {
	valid, e := localAddress(p.Service, p.URL)
	if e != nil || valid.URL != p.URL || len(p.URL) > 300 || !localID(model) || image != "" && !localID(image) {
		return LocalProfile{}, errLocalProfile
	}
	chat, picture := false, image == ""
	for _, m := range p.Models {
		if m.ID == model && m.Kind == llm.ModelKindChat {
			chat = true
		}
		if m.ID == image && m.Kind == llm.ModelKindImage {
			picture = true
		}
	}
	if !chat || !picture {
		return LocalProfile{}, errors.New("select an advertised chat model and optionally an image model")
	}
	return LocalProfile{Format: localProfileFormat, Service: p.Service, URL: p.URL, Model: model, ImageModel: image}, nil
}

func (p LocalSetup) WriteProfile(path, model, image string) error {
	profile, err := p.Profile(model, image)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}
	if len(raw)+1 > 4096 {
		return errLocalProfile
	}
	return createPrivateFile(path, append(raw, '\n'))
}

func createPrivateFile(path string, raw []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err = f.Write(raw); err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		_ = os.Remove(path)
	}
	return err
}
