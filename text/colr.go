// SPDX-License-Identifier: Unlicense OR MIT

package text

import (
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype/tables"
)

// colrSilhouette flattens a COLR color glyph into a single outline by
// collecting the outlines of all its layers. Fill paints are ignored, so the
// glyph is drawn in the text color. This keeps fonts that only provide color
// glyphs, such as Segoe UI Emoji, legible until full COLR rendering exists.
func colrSilhouette(face *font.Face, paint tables.PaintTable) font.GlyphOutline {
	var out font.GlyphOutline
	collectCOLR(face, paint, affineIdentity, &out, 0)
	return out
}

// affine is a 2x3 matrix in column order: xx, yx, xy, yy, dx, dy.
type affine [6]float32

var affineIdentity = affine{1, 0, 0, 1, 0, 0}

// mul returns m applied after a.
func (m affine) mul(a affine) affine {
	return affine{
		m[0]*a[0] + m[2]*a[1], m[1]*a[0] + m[3]*a[1],
		m[0]*a[2] + m[2]*a[3], m[1]*a[2] + m[3]*a[3],
		m[0]*a[4] + m[2]*a[5] + m[4], m[1]*a[4] + m[3]*a[5] + m[5],
	}
}

const maxCOLRDepth = 32

func collectCOLR(face *font.Face, paint tables.PaintTable, m affine, out *font.GlyphOutline, depth int) {
	if depth > maxCOLRDepth || paint == nil {
		return
	}
	addGlyph := func(gid font.GID) {
		o, ok := face.GlyphDataOutline(gid)
		if !ok {
			return
		}
		for _, s := range o.Segments {
			for i := range s.Args {
				x, y := s.Args[i].X, s.Args[i].Y
				s.Args[i].X = m[0]*x + m[2]*y + m[4]
				s.Args[i].Y = m[1]*x + m[3]*y + m[5]
			}
			out.Segments = append(out.Segments, s)
		}
	}
	next := func(p tables.PaintTable, m affine) { collectCOLR(face, p, m, out, depth+1) }

	switch p := paint.(type) {
	case tables.PaintColrLayersResolved: // COLRv0
		for _, l := range p {
			addGlyph(font.GID(l.GlyphID))
		}
	case tables.PaintColrLayers:
		if face.COLR == nil {
			return
		}
		layers, err := face.COLR.LayerList.Resolve(p)
		if err != nil {
			return
		}
		for _, l := range layers {
			next(l, m)
		}
	case tables.PaintGlyph:
		addGlyph(font.GID(p.GlyphID))
	case tables.PaintColrGlyph:
		if face.COLR == nil {
			return
		}
		if sub, ok := face.COLR.Search(tables.GlyphID(p.GlyphID)); ok {
			next(sub, m)
		}
	case tables.PaintTransform:
		t := p.Transform
		next(p.Paint, m.mul(affine{t.Xx, t.Yx, t.Xy, t.Yy, t.Dx, t.Dy}))
	case tables.PaintVarTransform:
		t := p.Transform
		next(p.Paint, m.mul(affine{t.Xx, t.Yx, t.Xy, t.Yy, t.Dx, t.Dy}))
	case tables.PaintTranslate:
		next(p.Paint, m.mul(affine{1, 0, 0, 1, float32(p.Dx), float32(p.Dy)}))
	case tables.PaintVarTranslate:
		next(p.Paint, m.mul(affine{1, 0, 0, 1, float32(p.Dx), float32(p.Dy)}))
	case tables.PaintComposite:
		next(p.BackdropPaint, m)
		next(p.SourcePaint, m)

	// Scale, rotate and skew are not applied yet; their child paints are
	// still collected so the glyph remains visible.
	case tables.PaintScale:
		next(p.Paint, m)
	case tables.PaintVarScale:
		next(p.Paint, m)
	case tables.PaintScaleAroundCenter:
		next(p.Paint, m)
	case tables.PaintVarScaleAroundCenter:
		next(p.Paint, m)
	case tables.PaintScaleUniform:
		next(p.Paint, m)
	case tables.PaintVarScaleUniform:
		next(p.Paint, m)
	case tables.PaintScaleUniformAroundCenter:
		next(p.Paint, m)
	case tables.PaintVarScaleUniformAroundCenter:
		next(p.Paint, m)
	case tables.PaintRotate:
		next(p.Paint, m)
	case tables.PaintVarRotate:
		next(p.Paint, m)
	case tables.PaintRotateAroundCenter:
		next(p.Paint, m)
	case tables.PaintVarRotateAroundCenter:
		next(p.Paint, m)
	case tables.PaintSkew:
		next(p.Paint, m)
	case tables.PaintVarSkew:
		next(p.Paint, m)
	case tables.PaintSkewAroundCenter:
		next(p.Paint, m)
	case tables.PaintVarSkewAroundCenter:
		next(p.Paint, m)
	}
}
