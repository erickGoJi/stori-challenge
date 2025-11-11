package email

import _ "embed"

//go:embed logo.svg
var LogoSVG string

//go:embed template.html
var TemplateHTML string
