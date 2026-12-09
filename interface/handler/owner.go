
package owner

import "net/http"

type OwnerPortHandler interface {
	CreateOwner(
		w http.ResponseWriter,
		r *http.Request,
	)

	GetOwnerByID(
		w http.ResponseWriter,
		r *http.Request,
	)

	ListOwners(
		w http.ResponseWriter,
		r *http.Request,
	)

	UpdateOwner(
		w http.ResponseWriter,
		r *http.Request,
	)

	UpdateOwnerStatus(
		w http.ResponseWriter,
		r *http.Request,
	)

	DeleteOwner(
		w http.ResponseWriter,
		r *http.Request,
	)
}
