package util

import (
	"net/http"

	"github.com/gophercloud/gophercloud/v2"
)

func IsNotFound(err error) bool {
	if _, ok := err.(gophercloud.ErrResourceNotFound); ok { // <-- this
		return true
	}

	return gophercloud.ResponseCodeIs(err, http.StatusNotFound)
}
