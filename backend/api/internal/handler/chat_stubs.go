package handler

import (
	"context"
	"errors"

	"github.com/alpham/api/internal/handler/gen"
)

var errNotYet = errors.New("not implemented yet")

func (s *Server) ChatSendMessage(context.Context, gen.ChatSendMessageRequestObject) (gen.ChatSendMessageResponseObject, error) {
	return nil, errNotYet
}
func (s *Server) ChatCancel(context.Context, gen.ChatCancelRequestObject) (gen.ChatCancelResponseObject, error) {
	return nil, errNotYet
}
func (s *Server) ChatUploadAttachment(context.Context, gen.ChatUploadAttachmentRequestObject) (gen.ChatUploadAttachmentResponseObject, error) {
	return nil, errNotYet
}
func (s *Server) ChatGetAttachment(context.Context, gen.ChatGetAttachmentRequestObject) (gen.ChatGetAttachmentResponseObject, error) {
	return nil, errNotYet
}
