package example

import (
	"testing"

	"github.com/joho/godotenv"
)

func TestEmbedding(t *testing.T) {
	godotenv.Load("../.env")

}
