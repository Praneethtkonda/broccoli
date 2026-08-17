package app

import (
	"github.com/projectbrocolli/projectbrocolli/templates"
)

func New(target, template string) error {
	return templates.Copy(template, target)
}

func ScaffoldCurrentDirectory(target, template string) error {
	return templates.CopyIntoEmpty(template, target)
}
