package response

import (
	"testing"
)

func TestAppError(t *testing.T) {
	err := NewAppError(400, ErrCodeBadRequest, "参数错误")

	if err.HTTPStatus != 400 {
		t.Errorf("HTTPStatus = %d, want 400", err.HTTPStatus)
	}
	if err.Code != ErrCodeBadRequest {
		t.Errorf("Code = %d, want %d", err.Code, ErrCodeBadRequest)
	}
	if err.Message != "参数错误" {
		t.Errorf("Message = %q, want %q", err.Message, "参数错误")
	}
}

func TestAppErrorImplementsError(t *testing.T) {
	err := NewAppError(404, ErrCodeNotFound, "未找到")
	msg := err.Error()
	if msg == "" {
		t.Fatal("Error() should return non-empty string")
	}
}

func TestErrorConstructors(t *testing.T) {
	tests := []struct {
		name       string
		fn         func(string) *AppError
		wantStatus int
		wantCode   int
	}{
		{"ErrBadRequest", ErrBadRequest, 400, ErrCodeBadRequest},
		{"ErrUnauthorized", ErrUnauthorized, 401, ErrCodeUnauthorized},
		{"ErrForbidden", ErrForbidden, 403, ErrCodeForbidden},
		{"ErrNotFound", ErrNotFound, 404, ErrCodeNotFound},
		{"ErrConflict", ErrConflict, 409, ErrCodeConflict},
		{"ErrInternal", ErrInternal, 500, ErrCodeInternal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.fn("test message")
			if err.HTTPStatus != tt.wantStatus {
				t.Errorf("HTTPStatus = %d, want %d", err.HTTPStatus, tt.wantStatus)
			}
			if err.Code != tt.wantCode {
				t.Errorf("Code = %d, want %d", err.Code, tt.wantCode)
			}
		})
	}
}

func TestErrorCodeConstants(t *testing.T) {
	if ErrCodeSuccess != 0 {
		t.Errorf("ErrCodeSuccess = %d, want 0", ErrCodeSuccess)
	}
	if ErrCodeSlugDuplicate != 40901 {
		t.Errorf("ErrCodeSlugDuplicate = %d, want 40901", ErrCodeSlugDuplicate)
	}
}
