package gcolor

import "strings"

// Paint chains styles onto text.
func Paint(text string, styles ...Style) string {
	if len(styles) == 0 {
		return text
	}
	var attrs []string
	for _, st := range styles {
		if st.bold {
			attrs = append(attrs, "1")
		}
		if st.underln {
			attrs = append(attrs, "4")
		}
		if st.fg != nil {
			attrs = append(attrs, fgCode(*st.fg))
		}
		if st.bg != nil {
			attrs = append(attrs, bgCode(*st.bg))
		}
	}
	if len(attrs) == 0 {
		return text
	}
	return "\x1b[" + strings.Join(attrs, ";") + "m" + text + reset
}

// New builds a custom style.
func New(opts ...func(*Style)) Style {
	s := newStyle()
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

func FG(code int) func(*Style) {
	return func(s *Style) { s.fg = &code }
}

func BG(code int) func(*Style) {
	return func(s *Style) { s.bg = &code }
}

func WithBold() func(*Style) {
	return func(s *Style) { s.bold = true }
}

func WithUnderline() func(*Style) {
	return func(s *Style) { s.underln = true }
}
