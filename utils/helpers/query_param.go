package helpers

import (
	"ST/constants"
	"net/http"
	"strconv"
	"strings"
)

func BuildFilterStruct(r *http.Request) constants.FilterParam {
	q := r.URL.Query()

	page, err := strconv.Atoi(q.Get("page"))
	filterParam := constants.FilterParam{}
	if err != nil || page <= 0 {
		page = 1
	}

	perPage, err := strconv.Atoi(q.Get("per_page"))
	if err != nil || perPage <= 0 {
		perPage = 10
	}
	// if err != nil{
	// 	return constants.FilterParam{},response.ErrPaginationPage.Code
	// }

	filterParam.Page = page
	filterParam.PerPage = perPage

	filterParam.Search = strings.TrimSpace(q.Get("search"))

	FilterCollector := make(map[string]interface{})

	for key, value := range q {
		if key == "page" || key == "per_page" || key == "search" {
			continue
		}

		FilterCollector[key] = strings.TrimSpace(value[0])

	}
	filterParam.Filter = FilterCollector
	return filterParam

}
