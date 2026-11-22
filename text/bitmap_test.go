package text

import (
	"os"
	"testing"

	"github.com/go-text/typesetting/font"
	gotextot "github.com/go-text/typesetting/font/opentype"
)

// TestGlyphOutlineOfBitmapGlyph: glyphs of fonts with black and white
// embedded bitmaps (Calibri of Windows) are drawn by their outlines; they
// were not drawn at all.
func TestGlyphOutlineOfBitmapGlyph(t *testing.T) {
	f, err := os.Open(`C:\Windows\Fonts\calibri.ttf`)
	if err != nil {
		t.Skip("no Calibri:", err)
	}
	defer f.Close()
	ld, err := gotextot.NewLoader(f)
	if err != nil {
		t.Fatal(err)
	}
	ft, err := font.NewFont(ld)
	if err != nil {
		t.Fatal(err)
	}
	face := font.NewFace(ft)
	face.SetPpem(13, 13)
	gid, _ := face.NominalGlyph('H')
	if _, ok := face.GlyphData(gid).(font.GlyphBitmap); !ok {
		t.Skip("Calibri has no embedded bitmap for H")
	}
	if o, ok := glyphOutline(face, gid); !ok || len(o.Segments) == 0 {
		t.Fatalf("no outline: %v, %d segments", ok, len(o.Segments))
	}
}
