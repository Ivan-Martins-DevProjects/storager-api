package service

import (
	"log"
	"time"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
)

// deliverMessage persiste a mensagem como pending, envia e atualiza o
// resultado para completed ou error. Falhas de envio ficam registradas em
// messages e não são devolvidas ao chamador.
func deliverMessage(
	messages repository.MessageRepository,
	sender EmailSender,
	message domain.Message,
) error {
	if err := messages.Create(message); err != nil {
		return err
	}

	if err := sender.Send(message); err != nil {
		log.Printf("[E-MAIL] falha ao enviar mensagem %s para %s: %v", message.ID, message.ToEmail, err)

		if markErr := messages.MarkError(message.ID, err.Error()); markErr != nil {
			log.Printf("[E-MAIL] falha ao registrar erro da mensagem %s: %v", message.ID, markErr)
		}

		return nil
	}

	if err := messages.MarkCompleted(message.ID, time.Now()); err != nil {
		log.Printf("[E-MAIL] falha ao concluir mensagem %s: %v", message.ID, err)
	}

	return nil
}
