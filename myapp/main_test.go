package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func TestHandler(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	tests := []struct {
		name           string
		request        events.LambdaFunctionURLRequest
		wantStatusCode int
		wantOutput     string
		wantError      bool
	}{
		{
			name: "valid POST request",
			request: events.LambdaFunctionURLRequest{
				Body: `{"input":"World"}`,
				RequestContext: events.LambdaFunctionURLRequestContext{
					HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{
						Method: "POST",
					},
				},
			},
			wantStatusCode: 200,
			wantOutput:     "Hello World",
			wantError:      false,
		},
		{
			name: "invalid method",
			request: events.LambdaFunctionURLRequest{
				RequestContext: events.LambdaFunctionURLRequestContext{
					HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{
						Method: "GET",
					},
				},
			},
			wantStatusCode: 405,
			wantOutput:     "method not allowed, use POST",
			wantError:      false,
		},
		{
			name: "invalid JSON body",
			request: events.LambdaFunctionURLRequest{
				Body: `{"invalid json"`,
				RequestContext: events.LambdaFunctionURLRequestContext{
					HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{
						Method: "POST",
					},
				},
			},
			wantStatusCode: 400,
			wantOutput:     "invalid JSON body",
			wantError:      false,
		},
		{
			name: "missing input field",
			request: events.LambdaFunctionURLRequest{
				Body: `{}`,
				RequestContext: events.LambdaFunctionURLRequestContext{
					HTTP: events.LambdaFunctionURLRequestContextHTTPDescription{
						Method: "POST",
					},
				},
			},
			wantStatusCode: 400,
			wantOutput:     "missing 'input' field in request body",
			wantError:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a new MyAppService instance for testing
			service := NewMyAppService(logger)
			got, err := service.handler(context.Background(), tt.request)

			// Check error
			if (err != nil) != tt.wantError {
				t.Errorf("handler() error = %v, wantError %v", err, tt.wantError)
				return
			}

			// Check status code
			if got.StatusCode != tt.wantStatusCode {
				t.Errorf("handler() statusCode = %v, want %v", got.StatusCode, tt.wantStatusCode)
			}

			// For 200 responses, check the response payload
			if tt.wantStatusCode == 200 {
				var resp ResponsePayload
				if err := json.Unmarshal([]byte(got.Body), &resp); err != nil {
					t.Fatalf("Failed to unmarshal response body: %v", err)
				}

				if resp.ExitCode != 0 {
					t.Errorf("handler() exitCode = %v, want 0", resp.ExitCode)
				}

				if resp.Output != tt.wantOutput+"\n" {
					t.Errorf("handler() output = %q, want %q", resp.Output, tt.wantOutput+"\n")
				}
			} else {
				// For non-200 responses, check the error message directly
				if got.Body != tt.wantOutput {
					t.Errorf("handler() body = %q, want %q", got.Body, tt.wantOutput)
				}
			}
		})
	}
}
