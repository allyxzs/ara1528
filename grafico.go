package main

import "fmt"

func graficoSVG() string {
	out, _ := compute(demoInput())
	max := 1.0
	for _, b := range out.Bars {
		if b.Value > max {
			max = b.Value
		}
	}
	s := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\" font-family=\"sans-serif\"><rect width=\"100%%\" height=\"100%%\" fill=\"#0b1220\"/><text x=\"24\" y=\"38\" fill=\"#eef2f7\" font-size=\"20\" font-weight=\"bold\">ARA 1528 · Will Checklist Builder</text>", 90+len(out.Bars)*44)
	for i, b := range out.Bars {
		y := 62 + i*44
		w := int(430 * b.Value / max)
		s += fmt.Sprintf("<text x=\"24\" y=\"%d\" fill=\"#cbd5e1\" font-size=\"13\">%s</text><rect x=\"230\" y=\"%d\" width=\"%d\" height=\"22\" rx=\"7\" fill=\"#e2e8f0\"/><text x=\"%d\" y=\"%d\" fill=\"#eef2f7\" font-size=\"13\">%.0f</text>", y+16, b.Label, y, w, 240+w, y+16, b.Value)
	}
	return s + "</svg>\n"
}
