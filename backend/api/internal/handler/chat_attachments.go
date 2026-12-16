package handler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"

	"github.com/alpham/api/internal/chat"
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/repository/db"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s *Server) ChatUploadAttachment(ctx context.Context, req gen.ChatUploadAttachmentRequestObject) (gen.ChatUploadAttachmentResponseObject, error) {
	c := ctx.(*gin.Context)
	uid := sessionUser(c)
	var data []byte
	var name string
	for {
		part, err := req.Body.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return newProblem(reqID(c), http.StatusBadRequest, "bad_request", "invalid multipart body"), nil
		}
		if part.FormName() != "file" {
			continue
		}
		name = chat.SafeName(part.FileName())
		data, err = io.ReadAll(io.LimitReader(part, chat.MaxPDFBytes+1))
		if err != nil {
			return newProblem(reqID(c), http.StatusBadRequest, "bad_request", "upload interrupted"), nil
		}
		break
	}
	if data == nil {
		return newProblem(reqID(c), http.StatusBadRequest, "missing_file", "thiếu trường file"), nil
	}
	mt, ok := chat.SniffAttachment(data)
	if !ok {
		return newProblem(reqID(c), http.StatusUnsupportedMediaType, "unsupported_type", "chỉ nhận ảnh PNG/JPEG/WebP hoặc PDF"), nil
	}
	switch err := chat.Validate(mt, data); {
	case errors.Is(err, chat.ErrTooLarge):
		return newProblem(reqID(c), http.StatusRequestEntityTooLarge, "too_large", "ảnh tối đa 5MB, PDF tối đa 15MB"), nil
	case errors.Is(err, chat.ErrTooManyPages):
		return newProblem(reqID(c), http.StatusRequestEntityTooLarge, "too_many_pages", "PDF tối đa 100 trang"), nil
	case err != nil:
		return newProblem(reqID(c), http.StatusUnsupportedMediaType, "unsupported_type", "định dạng không hỗ trợ"), nil
	}
	id := uuid.New()
	dir := filepath.Join(s.Cfg.UploadsDir, uuid.UUID(uid.Bytes).String())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return s.internal(c, "upload_failed", err), nil
	}
	path := filepath.Join(dir, id.String())
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return s.internal(c, "upload_failed", err), nil
	}
	sum := sha256.Sum256(data)
	row, err := s.Repo.Q.InsertAttachment(c, db.InsertAttachmentParams{ID: pgID(id), UserID: uid, Name: name, Mime: mt,
		Size: int64(len(data)), Sha256: hex.EncodeToString(sum[:]), Path: path})
	if err != nil {
		_ = os.Remove(path)
		return s.internal(c, "upload_failed", err), nil
	}
	return gen.ChatUploadAttachment201JSONResponse(gen.Attachment{Id: id, Name: row.Name, Mime: row.Mime, Size: row.Size}), nil
}

type fileResp struct {
	path, mime, name string
}

func (r fileResp) VisitChatGetAttachmentResponse(w http.ResponseWriter) error {
	f, err := os.Open(r.path)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return nil
	}
	defer func() { _ = f.Close() }()
	w.Header().Set("Content-Type", r.mime)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": r.name}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_, err = io.Copy(w, f)
	return err
}

func (s *Server) ChatGetAttachment(ctx context.Context, req gen.ChatGetAttachmentRequestObject) (gen.ChatGetAttachmentResponseObject, error) {
	c := ctx.(*gin.Context)
	a, err := s.Repo.Q.GetAttachmentOwned(c, db.GetAttachmentOwnedParams{ID: pgID(req.Id), UserID: sessionUser(c)})
	if err != nil {
		return newProblem(reqID(c), http.StatusNotFound, "not_found", "attachment not found"), nil
	}
	return fileResp{path: a.Path, mime: a.Mime, name: a.Name}, nil
}

// loadAttachment returns a chat.Loader reading the user's own attachment bytes from disk.
func (s *Server) loadAttachment(ctx context.Context, userID pgtype.UUID) chat.Loader {
	return func(fileID string) (chat.LoadedFile, error) {
		var id pgtype.UUID
		if err := id.Scan(fileID); err != nil {
			return chat.LoadedFile{}, err
		}
		a, err := s.Repo.Q.GetAttachmentOwned(ctx, db.GetAttachmentOwnedParams{ID: id, UserID: userID})
		if err != nil {
			return chat.LoadedFile{}, err
		}
		data, err := os.ReadFile(a.Path)
		if err != nil {
			return chat.LoadedFile{}, err
		}
		return chat.LoadedFile{Mime: a.Mime, Name: a.Name, Data: data}, nil
	}
}
