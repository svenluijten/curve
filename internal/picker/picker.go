// Package picker asks which broken Herd links to remove.
package picker

import (
	"errors"

	"github.com/charmbracelet/huh"
	"github.com/svenluijten/curve/internal/site"
)

// Pick shows every link, all selected, and returns the ones the user kept selected.
// Cancelling returns nothing.
func Pick(links []site.Link) ([]site.Link, error) {
	var options []huh.Option[site.Link]
	for _, link := range links {
		options = append(options, huh.NewOption(link.Name+"  → "+link.Target, link).Selected(true))
	}

	var selected []site.Link
	err := huh.NewMultiSelect[site.Link]().
		Title("Remove broken Herd links").
		Description("space: toggle · enter: confirm · ctrl+c: cancel").
		Options(options...).
		Value(&selected).
		Run()
	if errors.Is(err, huh.ErrUserAborted) {
		return nil, nil
	}
	return selected, err
}
