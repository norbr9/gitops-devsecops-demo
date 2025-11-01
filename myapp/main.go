package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"gopkg.in/yaml.v2"
)

// ResponsePayload is the JSON structure we return to the HTTP client
type ResponsePayload struct {
	Cmd      string `json:"cmd"`
	Output   string `json:"output"`
	ExitCode int    `json:"exit_code"`
}

func main() {
	var doc interface{}
	_ = yaml.Unmarshal([]byte("key: value"), &doc)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{}))

	myAppService := NewMyAppService(logger)
	lambda.Start(myAppService.handler)
}

type MyAppService struct {
	logger *slog.Logger
}

func NewMyAppService(logger *slog.Logger) *MyAppService {
	return &MyAppService{
		logger: logger,
	}
}

func (s *MyAppService) handler(ctx context.Context, req events.LambdaFunctionURLRequest) (events.LambdaFunctionURLResponse, error) {
	if req.RequestContext.HTTP.Method != "POST" {
		return events.LambdaFunctionURLResponse{StatusCode: 405, Body: "method not allowed, use POST"}, nil
	}

	var requestBody struct {
		Input string `json:"input"`
	}
	if err := json.Unmarshal([]byte(req.Body), &requestBody); err != nil {
		return events.LambdaFunctionURLResponse{StatusCode: 400, Body: "invalid JSON body"}, nil
	}

	if requestBody.Input == "" {
		return events.LambdaFunctionURLResponse{StatusCode: 400, Body: "missing 'input' field in request body"}, nil
	}

	input := requestBody.Input

	cmdStr := fmt.Sprintf("echo Hello %s", input)
	cmd := exec.Command("sh", "-c", cmdStr)

	out, err := cmd.CombinedOutput()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}

	attrs := []any{
		slog.String("cmd", cmdStr),
		slog.String("output", string(out)),
		slog.Int("exit_code", exitCode),
	}
	if err != nil {
		attrs = append(attrs, slog.String("error", err.Error()))
		s.logger.Error("command_executed", attrs...)
	} else {
		s.logger.Info("command_executed", attrs...)
	}

	payload := ResponsePayload{Cmd: cmdStr, Output: string(out), ExitCode: exitCode}
	b, _ := json.MarshalIndent(payload, "", "  ")

	status := 200
	if err != nil && exitCode != 0 {
		status = 500
	}

	return events.LambdaFunctionURLResponse{
		StatusCode: status,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(b),
	}, nil
}
