package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlers(t *testing.T) {
	tests := []struct {
		name           string
		handler        http.HandlerFunc
		expectedStatus int
		expectedBody   string
		expectNonEmpty bool
	}{
		{
			name:           "Home Handler",
			handler:        home,
			expectedStatus: http.StatusOK,
			expectedBody:   "Welcome to the Shapes API\n",
		},
		{
			name:           "Health Handler",
			handler:        health,
			expectedStatus: http.StatusOK,
			expectedBody:   "Server is running\n",
		},
		{
			name:           "About Handler",
			handler:        about,
			expectedStatus: http.StatusOK,
			expectedBody:   "Wasani Castillo\n",
		},
		{
			name:           "Time Handler",
			handler:        temps,
			expectedStatus: http.StatusOK,
			expectNonEmpty: true,
		},
		{
			name:           "Anthem Handler",
			handler:        anthemJamaica,
			expectedStatus: http.StatusOK,
			expectedBody: "Eternal Father, bless our land\n" +
				"Guard us with Thy mighty hand\n" +
				"Keep us free from evil powers\n" +
				"Be our light through countless hours\n" +
				"To our leaders, Great Defender\n" +
				"Grant true wisdom from above\n" +
				"Justice, truth be ours forever\n" +
				"Jamaica, land we love.\n" +
				"Jamaica, Jamaica, Jamaica land we love.\n" +
				"Teach us true respect for all\n" +
				"Stir response to duty's call\n" +
				"Strengthen us the weak to cherish\n" +
				"Give us vision lest we perish\n" +
				"Knowledge send us, Heavenly Father\n" +
				"Grant true wisdom from above\n" +
				"Justice, truth be ours forever\n" +
				"Jamaica, land we love.\n" +
				"Jamaica, Jamaica, Jamaica land we love.\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			rr := httptest.NewRecorder()

			tt.handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("status = %v, want %v", rr.Code, tt.expectedStatus)
			}

			body := rr.Body.String()

			if tt.expectNonEmpty {
				if body == "" {
					t.Errorf("expected non-empty body")
				}
			} else {
				if body != tt.expectedBody {
					t.Errorf("body = %q, want %q", body, tt.expectedBody)
				}
			}
		})
	}
}
