package conversations

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateTitle(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "short content",
			content: "Hello world",
			want:    "Hello world",
		},
		{
			name:    "exactly 10 words",
			content: "one two three four five six seven eight nine ten",
			want:    "one two three four five six seven eight nine ten",
		},
		{
			name:    "more than 10 words",
			content: "one two three four five six seven eight nine ten eleven twelve thirteen",
			want:    "one two three four five six seven eight nine ten...",
		},
		{
			name:    "empty content",
			content: "",
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateTitle(tt.content)
			assert.Equal(t, tt.want, got)
		})
	}
}
