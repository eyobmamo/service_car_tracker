package response

import "net/http"

type ResponseObject struct {
	Type    Type   `json:"type"`
	Code    string `json:"code"`
	Status  int    `json:"status"`
	Message string `json:"message"`
}

type Type string

const (
	Success Type = "SUCCESS"
	Error   Type = "ERROR"
)

// responseCodes := make(map(string)ResponseObj)

var ResponseCodeList = []ResponseObject{
	ErrInvalidInput,
	SuccUserCreated,
	SuccUserFetchedByID,
	SuccOwnerListFetch,
	SuccOwnerUpdated,
	SuccOwnerDeleted,
	ErrGroupNotFound,
}

var (
	ErrInvalidInput     = ResponseObject{Type: Error, Code: "invalid_input", Status: http.StatusBadRequest, Message: "Invalid input"}
	SuccUserCreated     = ResponseObject{Type: Success, Code: "user_created", Status: http.StatusCreated, Message: "User created successfully"}
	SuccUserFetchedByID = ResponseObject{Type: Success, Code: "user_fetched_by_id", Status: http.StatusOK, Message: "User fetched by ID successfully"}
	SuccownerUpdated    = ResponseObject{Type: Success, Code: "owner_updated", Status: http.StatusOK, Message: "Owner updated successfully"}
	SuccOwnerListFetch  = ResponseObject{Type: Success, Code: "owner_list_fetched", Status: http.StatusOK, Message: "Owner list fetched successfully"}
	SuccOwnerUpdated    = ResponseObject{Type: Success, Code: "owner_updated", Status: http.StatusOK, Message: "Owner updated successfully"}
	SuccOwnerDeleted    = ResponseObject{Type: Success, Code: "owner_deleted", Status: http.StatusOK, Message: "Owner deleted successfully"}
	ErrGroupNotFound    = ResponseObject{Type: Error, Code: "group_not_found", Status: http.StatusNotFound, Message: "Telegram group mapping not found"}
	SuccGroupfetched    = ResponseObject{Type: Success, Code: "group_fetched", Status: http.StatusOK, Message: "Telegram group fetched successfully"}
	SuccGroupMappingFetched = ResponseObject{Type: Success, Code: "group_mapping_fetched", Status: http.StatusOK, Message: "Telegram group mapping fetched successfully"}
)
