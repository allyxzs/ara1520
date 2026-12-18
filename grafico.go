package main

import "fmt"

func GraficoSVG(res Result) string {
	h := 90 + len(res.Items)*46
	s := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 %d" role="img" aria-label="ARA 1520 chart"><rect width="900" height="%d" fill="#0b0d12"/><text x="36" y="48" fill="#f4f1ea" font-family="sans-serif" font-size="28" font-weight="bold">ARA 1520 — Meeting Minutes Keeper</text>`, h, h)
	for i, it := range res.Items {
		y := 78 + i*46
		w := int(it.Value * 4.2)
		if w < 4 {
			w = 4
		}
		s += fmt.Sprintf(`<text x="36" y="%d" fill="#cfc8b8" font-family="sans-serif" font-size="17">%s</text><rect x="380" y="%d" width="%d" height="22" rx="11" fill="#e7c873"/><text x="%d" y="%d" fill="#f4f1ea" font-family="sans-serif" font-size="17">%.0f</text>`, y+17, esc(trunc(it.Title, 34)), y, w, 392+w, y+17, it.Value)
	}
	return s + "</svg>\n"
}
