package response

import (
	"encoding/json"
	"net/http"
	"strings"
)

func ResposeByCode(code string) (ResponseObject, bool) {
	for _, RS := range ResponseCodeList {
		if RS.Code == code {
			return RS, true
		}
	}
	return ResponseObject{}, false
}

type StandardResponse struct {
	Ok      bool        `json:"ok"`
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func ErrorFormater(code string) ResponseObject {
	return ResponseObject{
		Type:    Error,
		Status:  StatusBadRequest,
		Message: strings.ToUpper(strings.ReplaceAll(code, "_", " ")),
	}
}
func SendSuccessRespose(w http.ResponseWriter, code string, data interface{}) {

	RC, isCodeFound := ResposeByCode(code)
	w.Header().Set("Content-Type", "application/json")
	if !isCodeFound {
		RC = ErrorFormater(code)
		w.WriteHeader(StatusInternalServerError)

		if err := json.NewEncoder(w).Encode(RC); err != nil {
			w.WriteHeader(StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":      false,
				"status":  StatusInternalServerError,
				"message": "Failed to find code in response in list",
			})
		}
		return
	}

	w.WriteHeader(RC.Status)

	respose := StandardResponse{
		Ok:      true,
		Status:  RC.Status,
		Message: RC.Message,
		Data:    data,
	}

	if err := json.NewEncoder(w).Encode(respose); err != nil {
		w.WriteHeader(StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"status":  StatusInternalServerError,
			"message": "Failed to encode response",
		})
	}
}

func SendErrorResponse(w http.ResponseWriter, code string, data map[string]interface{}) {
	w.Header().Set("Content-Type", "application/json")

	RC, isCodeFound := ResposeByCode(code)

	if !isCodeFound {
		w.WriteHeader(StatusBadRequest)
		RC = ErrorFormater(code)
		w.WriteHeader(StatusInternalServerError)
		if err := json.NewEncoder(w).Encode(RC); err != nil {
			w.WriteHeader(StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"ok":      false,
				"status":  StatusInternalServerError,
				"message": data,
			})

		}
		return
	}

	w.WriteHeader(RC.Status)

	respose := StandardResponse{
		Ok:      false,
		Status:  RC.Status,
		Message: RC.Message,
		Data:    data,
	}

	if err := json.NewEncoder(w).Encode(respose); err != nil {
		w.WriteHeader(StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":      false,
			"status":  StatusInternalServerError,
			"message": "Failed to encode response",
		})
	}
}

// func SendErrorResponse(w http.ResponseWriter, responseCode ResponseObject, details map[string]interface{}) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(responseCode.Status)

// 	response := StandardResponse{
// 		Status:  responseCode.Status,
// 		Message: responseCode.Message,
// 	}

// 	if err := json.NewEncoder(w).Encode(response); err != nil {
// 		// Fallback to basic error response if encoding fails
// 		w.WriteHeader(StatusInternalServerError)
// 		json.NewEncoder(w).Encode(map[string]interface{}{
// 			"ok":      false,
// 			"status":  StatusInternalServerError,
// 			"message": "Failed to encode response",
// 		})
// 	}
// }
