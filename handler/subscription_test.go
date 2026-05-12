package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"subscription-service/model"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCreateSubscription(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testUUID := uuid.New()
	reqBody := model.CreateSubscriptionRequest{
		ServiceName: "Yandex Plus",
		Price:       400,
		UserID:      testUUID,
		StartDate:   "07-2025",
	}

	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest(
		http.MethodPost,
		"/subscriptions",
		bytes.NewBuffer(jsonBody),
	)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	router := gin.Default()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response model.Subscription
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Yandex Plus", response.ServiceName)
}

func TestInvalidDate(t *testing.T) {
	testCases := []struct {
		name  string
		date  string
		valid bool
	}{
		{"Valid date", "01-2024", true},
		{"Invalid month", "13-2024", false},
		{"Invalid format", "2024-01", false},
		{"Month 00", "00-2024", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			valid := isValidDateFormat(tc.date)
			assert.Equal(t, tc.valid, valid)
		})
	}
}

func isValidDateFormat(date string) bool {
	pattern := `^(0[1-9]|1[0-2])-\d{4}$`
	matched, _ := regexp.MatchString(pattern, date)
	return matched
}
