// This file is intentionally NOT code-generated.

package account

import (
	"encoding/json"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/accounts"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/packages/pagination"
)

type accountsPage = pagination.V4PagePaginationArray[accounts.Account]

// accountsPager ends the list when the API stops advancing. With an
// account-owned token, GET /accounts ignores page and returns the token's
// account on every page, so GetNextPage, which stops only on an empty page,
// would fetch it until max_items.
type accountsPager struct {
	lastPage int64
}

// repeated reports whether page is a page number the API already returned.
func (p *accountsPager) repeated(page *accountsPage) bool {
	current := page.ResultInfo.Page
	if current > 0 && current <= p.lastPage {
		return true
	}
	p.lastPage = current
	return false
}

// isLastAccountsPage reports whether no page can follow page: it is at or past
// the total_pages the API reported, or shorter than the per_page it used.
func isLastAccountsPage(page *accountsPage) bool {
	info := page.ResultInfo
	totalPages := accountsTotalPages(page)
	if totalPages > 0 && info.Page > 0 && info.Page >= totalPages {
		return true
	}
	return info.PerPage > 0 && int64(len(page.Result)) < info.PerPage
}

// accountsTotalPages reads result_info.total_pages, which the SDK's pager does
// not model. It returns 0 when the field is missing or unreadable.
func accountsTotalPages(page *accountsPage) int64 {
	var info struct {
		TotalPages float64 `json:"total_pages"`
	}
	if err := json.Unmarshal([]byte(page.ResultInfo.JSON.RawJSON()), &info); err != nil {
		return 0
	}
	return int64(info.TotalPages)
}
