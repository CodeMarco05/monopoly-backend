package handler

import "net/http"

// Me returns the profile and stats of the logged in user.
func (a *API) Me(w http.ResponseWriter, r *http.Request) {
	me, err := a.Users.Me(r.Context(), identity(r).ID)
	respond(w, http.StatusOK, me, err)
}
