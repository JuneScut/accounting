package testutil

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"testing"
)

func Get(t *testing.T, url string) *http.Response {
	t.Helper()

	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("get %s: %v", url, err)
	}

	return resp
}

func PostJSON(t *testing.T, url string, payload string) *http.Response {
	t.Helper()

	resp, err := http.Post(url, "application/json", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("post %s: %v", url, err)
	}

	return resp
}

func PatchJSON(t *testing.T, url string, payload string) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodPatch, url, strings.NewReader(payload))
	if err != nil {
		t.Fatalf("build patch request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("patch %s: %v", url, err)
	}

	return resp
}

func Body(t *testing.T, resp *http.Response) string {
	t.Helper()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	return string(data)
}

func PostMultipartFile(t *testing.T, url string, fieldName string, filePath string) *http.Response {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	fileWriter, err := writer.CreateFormFile(fieldName, filePath)
	if err != nil {
		t.Fatalf("create multipart file part: %v", err)
	}

	file, err := os.Open(filePath)
	if err != nil {
		t.Fatalf("open multipart file: %v", err)
	}
	defer file.Close()

	if _, err := io.Copy(fileWriter, file); err != nil {
		t.Fatalf("copy multipart file: %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	resp, err := http.Post(url, writer.FormDataContentType(), &body)
	if err != nil {
		t.Fatalf("post multipart %s: %v", url, err)
	}

	return resp
}
