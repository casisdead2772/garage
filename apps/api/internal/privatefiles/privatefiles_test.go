package privatefiles

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func testJPEG(t *testing.T) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, image.NewGray(image.Rect(0, 0, 4, 4)), nil); err != nil {
		t.Fatal(err)
	}
	// A comment segment right after the start marker, as a camera would write its data.
	comment := append([]byte{0xff, 0xfe, 0x00, 0x0c}, "GPS SECRET"...)
	data := buffer.Bytes()
	return append(append(append([]byte{}, data[:2]...), comment...), data[2:]...)
}

func TestPrepare(t *testing.T) {
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, image.NewGray(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, upload, wantName, wantType string
		data                             []byte
	}{
		{"jpeg under another name", `C:\docs\чек.exe`, "чек.jpg", "image/jpeg", testJPEG(t)},
		{"png", "../../a.png", "a.png", "image/png", pngData.Bytes()},
		{"pdf", "", "file.pdf", "application/pdf", []byte("%PDF-1.4\n%%EOF\n")},
	} {
		file, err := Prepare(test.upload, test.data)
		if err != nil {
			t.Fatalf("%s: %v", test.name, err)
		}
		if file.Name != test.wantName || file.ContentType != test.wantType {
			t.Errorf("%s: got %q, %q", test.name, file.Name, file.ContentType)
		}
		if bytes.Contains(file.Data, []byte("SECRET")) {
			t.Errorf("%s: metadata is still there", test.name)
		}
	}
	for name, data := range map[string][]byte{
		"empty": nil, "html": []byte("<html><script>"), "cut pdf": []byte("%PDF-1.4\n"),
		"jpeg header only": {0xff, 0xd8, 0xff, 0xe0}, "gif": []byte("GIF89a..."),
	} {
		if _, err := Prepare("a.jpg", data); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestStore(t *testing.T) {
	store := Store{Dir: filepath.Join(t.TempDir(), "private")}
	if keys, err := store.KeysBefore(time.Now()); err != nil || len(keys) != 0 {
		t.Fatalf("missing directory: %v, %v", keys, err)
	}
	key, err := store.Save([]byte("content"))
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(store.Dir, key))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode: %v, %v", info, err)
	}
	if data, err := store.Read(key); err != nil || string(data) != "content" {
		t.Fatalf("read: %q, %v", data, err)
	}
	if _, err := store.Read("../" + key); err == nil {
		t.Fatal("a path was accepted as a key")
	}
	if keys, err := store.KeysBefore(time.Now().Add(time.Hour)); err != nil || len(keys) != 1 {
		t.Fatalf("keys: %v, %v", keys, err)
	}
	if err := errors.Join(store.Remove(key), store.Remove(key)); err != nil {
		t.Fatal(err)
	}
}
