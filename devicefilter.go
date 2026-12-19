package main

import (
	"html/template"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Elvand-Lie/sismul-net/internal/store"
)

const devicesPerPage = 20

// deviceFilter is the device list's search, filter and page, read from the query
// string so a filtered list survives HTMX polling and can be bookmarked.
type deviceFilter struct {
	Query, State, Region string
	Page                 int
}

var filterStates = []string{"pending", "active", "revoking", "revoked"}

func readFilter(c *gin.Context) deviceFilter {
	f := deviceFilter{Query: strings.TrimSpace(c.Query("q")), State: c.Query("state"), Region: c.Query("region")}
	if len([]rune(f.Query)) > 100 {
		f.Query = string([]rune(f.Query)[:100])
	}
	if !slices.Contains(filterStates, f.State) {
		f.State = ""
	}
	if len(f.Region) > 64 {
		f.Region = ""
	}
	f.Page, _ = strconv.Atoi(c.Query("page"))
	f.Page = max(f.Page, 1)
	return f
}

// Active reports whether any filter narrows the list.
func (f deviceFilter) Active() bool { return f.Query != "" || f.State != "" || f.Region != "" }

// WithPage encodes the filter for a link to the given page.
func (f deviceFilter) WithPage(page int) template.URL {
	v := url.Values{}
	if f.Query != "" {
		v.Set("q", f.Query)
	}
	if f.State != "" {
		v.Set("state", f.State)
	}
	if f.Region != "" {
		v.Set("region", f.Region)
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	return template.URL(v.Encode()) // url.Values.Encode escapes every value
}

// Encode keeps the current page, for the table's polling request.
func (f deviceFilter) Encode() template.URL { return f.WithPage(f.Page) }

func (f deviceFilter) matches(d store.Device) bool {
	if f.State != "" && d.State != f.State || f.Region != "" && d.NodeID != f.Region {
		return false
	}
	if f.Query == "" {
		return true
	}
	q := strings.ToLower(f.Query)
	for _, field := range []string{d.Name, d.OwnerEmail, d.Region, d.NodeID, d.Address} {
		if strings.Contains(strings.ToLower(field), q) {
			return true
		}
	}
	return false
}

// devicePage describes the slice of the filtered list being shown.
type devicePage struct {
	Number, Pages, Total, From, To int
}

func (p devicePage) HasPrev() bool { return p.Number > 1 }
func (p devicePage) HasNext() bool { return p.Number < p.Pages }

// filterDevices applies the filter, then cuts out the requested page (clamped to
// the last page, so a list that shrank under polling never shows an empty page).
func filterDevices(devices []store.Device, f deviceFilter) ([]store.Device, devicePage) {
	matched := []store.Device{}
	for _, d := range devices {
		if f.matches(d) {
			matched = append(matched, d)
		}
	}
	p := devicePage{Total: len(matched), Pages: max((len(matched)+devicesPerPage-1)/devicesPerPage, 1)}
	p.Number = min(max(f.Page, 1), p.Pages)
	start := (p.Number - 1) * devicesPerPage
	end := min(start+devicesPerPage, len(matched))
	if p.Total > 0 {
		p.From, p.To = start+1, end
	}
	return matched[start:end], p
}
