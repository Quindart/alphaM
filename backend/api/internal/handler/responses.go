package handler

import (
	"encoding/json"
	"net/http"

	"github.com/alpham/api/internal/httpx"
)

type problemResp struct {
	p       httpx.Problem
	cookies []*http.Cookie
}

func newProblem(reqID string, status int, code, detail string) problemResp {
	return problemResp{p: httpx.Problem{Type: "https://alpham.local/problems/" + code, Title: http.StatusText(status),
		Status: status, Detail: detail, Code: code, RequestID: reqID}}
}

func (r problemResp) write(w http.ResponseWriter) error {
	for _, c := range r.cookies {
		http.SetCookie(w, c)
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(r.p.Status)
	return json.NewEncoder(w).Encode(r.p)
}

func (r problemResp) VisitAuthGoogleLoginResponse(w http.ResponseWriter) error     { return r.write(w) }
func (r problemResp) VisitAuthGoogleCallbackResponse(w http.ResponseWriter) error  { return r.write(w) }
func (r problemResp) VisitAuthLogoutResponse(w http.ResponseWriter) error          { return r.write(w) }
func (r problemResp) VisitAuthLogoutAllResponse(w http.ResponseWriter) error       { return r.write(w) }
func (r problemResp) VisitGetMeResponse(w http.ResponseWriter) error               { return r.write(w) }
func (r problemResp) VisitAdminListUsersResponse(w http.ResponseWriter) error      { return r.write(w) }
func (r problemResp) VisitAdminUpdateUserResponse(w http.ResponseWriter) error     { return r.write(w) }
func (r problemResp) VisitAdminListAuditLogsResponse(w http.ResponseWriter) error  { return r.write(w) }
func (r problemResp) VisitSystemPingAnalysisResponse(w http.ResponseWriter) error  { return r.write(w) }
func (r problemResp) VisitChatDemoStreamResponse(w http.ResponseWriter) error      { return r.write(w) }
func (r problemResp) VisitAdminListLLMKeysResponse(w http.ResponseWriter) error    { return r.write(w) }
func (r problemResp) VisitAdminCreateLLMKeysResponse(w http.ResponseWriter) error  { return r.write(w) }
func (r problemResp) VisitAdminUpdateLLMKeyResponse(w http.ResponseWriter) error   { return r.write(w) }
func (r problemResp) VisitAdminDeleteLLMKeyResponse(w http.ResponseWriter) error   { return r.write(w) }
func (r problemResp) VisitAdminReorderLLMKeysResponse(w http.ResponseWriter) error { return r.write(w) }
func (r problemResp) VisitAdminTestLLMKeyResponse(w http.ResponseWriter) error     { return r.write(w) }
func (r problemResp) VisitChatListConversationsResponse(w http.ResponseWriter) error {
	return r.write(w)
}
func (r problemResp) VisitChatCreateConversationResponse(w http.ResponseWriter) error {
	return r.write(w)
}
func (r problemResp) VisitChatGetConversationResponse(w http.ResponseWriter) error { return r.write(w) }
func (r problemResp) VisitChatUpdateConversationResponse(w http.ResponseWriter) error {
	return r.write(w)
}
func (r problemResp) VisitChatDeleteConversationResponse(w http.ResponseWriter) error {
	return r.write(w)
}
func (r problemResp) VisitChatListMessagesResponse(w http.ResponseWriter) error { return r.write(w) }
func (r problemResp) VisitChatForkConversationResponse(w http.ResponseWriter) error {
	return r.write(w)
}
func (r problemResp) VisitChatMessageFeedbackResponse(w http.ResponseWriter) error { return r.write(w) }
func (r problemResp) VisitChatSendMessageResponse(w http.ResponseWriter) error     { return r.write(w) }
func (r problemResp) VisitChatCancelResponse(w http.ResponseWriter) error          { return r.write(w) }
func (r problemResp) VisitChatUploadAttachmentResponse(w http.ResponseWriter) error {
	return r.write(w)
}
func (r problemResp) VisitChatGetAttachmentResponse(w http.ResponseWriter) error { return r.write(w) }

type redirectResp struct {
	location string
	cookies  []*http.Cookie
}

func (r redirectResp) write(w http.ResponseWriter) error {
	for _, c := range r.cookies {
		http.SetCookie(w, c)
	}
	w.Header().Set("Location", r.location)
	w.WriteHeader(http.StatusFound)
	return nil
}
func (r redirectResp) VisitAuthGoogleLoginResponse(w http.ResponseWriter) error    { return r.write(w) }
func (r redirectResp) VisitAuthGoogleCallbackResponse(w http.ResponseWriter) error { return r.write(w) }

type noContentResp struct{ cookies []*http.Cookie }

func (r noContentResp) write(w http.ResponseWriter) error {
	for _, c := range r.cookies {
		http.SetCookie(w, c)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
func (r noContentResp) VisitAuthLogoutResponse(w http.ResponseWriter) error    { return r.write(w) }
func (r noContentResp) VisitAuthLogoutAllResponse(w http.ResponseWriter) error { return r.write(w) }

func (r problemResp) VisitAdminListIntegrationsResponse(w http.ResponseWriter) error {
	return r.write(w)
}
func (r problemResp) VisitAdminSaveIntegrationResponse(w http.ResponseWriter) error {
	return r.write(w)
}
func (r problemResp) VisitAdminPatchIntegrationResponse(w http.ResponseWriter) error {
	return r.write(w)
}
func (r problemResp) VisitAdminTestIntegrationResponse(w http.ResponseWriter) error {
	return r.write(w)
}

func (r problemResp) VisitAdminListPipelinesResponse(w http.ResponseWriter) error  { return r.write(w) }
func (r problemResp) VisitAdminCreatePipelineResponse(w http.ResponseWriter) error { return r.write(w) }
func (r problemResp) VisitAdminGetPipelineResponse(w http.ResponseWriter) error    { return r.write(w) }
func (r problemResp) VisitAdminUpdatePipelineResponse(w http.ResponseWriter) error { return r.write(w) }
func (r problemResp) VisitAdminPatchPipelineResponse(w http.ResponseWriter) error  { return r.write(w) }
func (r problemResp) VisitAdminDeletePipelineResponse(w http.ResponseWriter) error { return r.write(w) }
func (r problemResp) VisitAdminListPipelineNodeTypesResponse(w http.ResponseWriter) error {
	return r.write(w)
}

func (r problemResp) VisitAdminRunPipelineResponse(w http.ResponseWriter) error { return r.write(w) }
func (r problemResp) VisitAdminCancelPipelineRunResponse(w http.ResponseWriter) error {
	return r.write(w)
}
func (r problemResp) VisitAdminListPipelineRunsResponse(w http.ResponseWriter) error {
	return r.write(w)
}
