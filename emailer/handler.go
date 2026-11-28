package emailer

import (
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// EmailPath is the only path the Emailer serves.
const EmailPath = "/Emailer/email"

// NewHandler serves POST /Emailer/email with Gin: 204 for a valid email, 400 for a malformed body, 405 for any
// other method, and 404 for any other path.
func NewHandler() http.Handler {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Any(EmailPath, handleEmail)
	return engine
}

func handleEmail(c *gin.Context) {
	if c.Request.Method != http.MethodPost {
		writeStatus(c, http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		writeStatus(c, http.StatusBadRequest)
		return
	}
	email, err := ParseEmail(body)
	if errors.Is(err, ErrMalformedEmail) {
		log.Printf("Rejected malformed email request: %v", err)
		writeStatus(c, http.StatusBadRequest)
		return
	}
	if err != nil {
		writeStatus(c, http.StatusInternalServerError)
		return
	}
	log.Printf("Received email for %s with subject %q: %s", email.Email, email.Subject, email.Body)
	writeStatus(c, http.StatusNoContent)
}

func writeStatus(c *gin.Context, status int) {
	c.Header("Content-Type", "application/json")
	c.Status(status)
}
