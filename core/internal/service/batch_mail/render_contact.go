package batch_mail

import (
	"context"

	"billionmail-core/internal/model/entity"
)

// RenderForContact renders a template's content and subject for one contact,
// with an unsubscribe link, the same way send-API mails are rendered. Used by
// automation flows.
func RenderForContact(ctx context.Context, content, subject string, templateId int, addresser string, contact entity.Contact) (string, string) {
	tpl := &entity.ApiTemplates{TemplateId: templateId, Unsubscribe: 1}
	return processMailContentAndSubject(ctx, content, subject, tpl, contact, ApiMailLog{
		Recipient: contact.Email,
		Addresser: addresser,
	})
}
