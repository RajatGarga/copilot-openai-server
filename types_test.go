package main

import (
	"testing"
)

func TestGetContentText(t *testing.T) {
	tests := []struct {
		name    string
		content interface{}
		want    string
		wantErr bool
	}{
		{
			name:    "string content",
			content: "Hello, world!",
			want:    "Hello, world!",
			wantErr: false,
		},
		{
			name:    "nil content",
			content: nil,
			want:    "",
			wantErr: false,
		},
		{
			name: "array with single text part",
			content: []interface{}{
				map[string]interface{}{"type": "text", "text": "Hello"},
			},
			want:    "Hello",
			wantErr: false,
		},
		{
			name: "array with multiple text parts",
			content: []interface{}{
				map[string]interface{}{"type": "text", "text": "Hello"},
				map[string]interface{}{"type": "text", "text": " World"},
			},
			want:    "Hello World",
			wantErr: false,
		},
		{
			name: "array with unsupported content type",
			content: []interface{}{
				map[string]interface{}{"type": "image_url", "image_url": map[string]interface{}{"url": "http://example.com/img.png"}},
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "array with non-object element",
			content: []interface{}{
				"not an object",
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "array with missing type field",
			content: []interface{}{
				map[string]interface{}{"text": "Hello"},
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "array with missing text field",
			content: []interface{}{
				map[string]interface{}{"type": "text"},
			},
			want:    "",
			wantErr: true,
		},
		{
			name:    "invalid content type - number",
			content: 42,
			want:    "",
			wantErr: true,
		},
		{
			name:    "invalid content type - boolean",
			content: true,
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getContentText(tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("getContentText() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("getContentText() = %q, want %q", got, tt.want)
			}
		})
	}
}
