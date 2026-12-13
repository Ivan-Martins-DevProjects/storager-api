package token

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJwtTokenCarregaTutorialCompleted(t *testing.T) {
	secret := []byte("test-secret")
	roles := []uuid.UUID{uuid.New()}

	for _, completed := range []bool{false, true} {
		completedTutorials := []string{}
		if completed {
			completedTutorials = []string{"dashboard"}
		}

		created := NewJwtToken(
			uuid.NewString(),
			uuid.NewString(),
			HS256,
			time.Now().Add(time.Hour).Unix(),
			roles,
			completed,
			completedTutorials,
		)

		if err := created.GenerateToken(secret); err != nil {
			t.Fatalf("erro ao gerar token: %v", err)
		}

		decoded, err := DecodeToken(created.GetValue(), secret)
		if err != nil {
			t.Fatalf("erro ao decodificar token: %v", err)
		}

		if decoded.TutorialCompleted != completed {
			t.Fatalf("esperado tutorial_completed=%v, recebido %v", completed, decoded.TutorialCompleted)
		}

		if len(decoded.CompletedTutorials) != len(completedTutorials) {
			t.Fatalf(
				"esperado %d tutoriais concluídos, recebido %d",
				len(completedTutorials),
				len(decoded.CompletedTutorials),
			)
		}
	}
}
