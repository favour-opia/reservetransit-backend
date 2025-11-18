package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// EmailService sends transactional emails via Resend
type EmailService struct {
	apiKey   string
	fromAddr string
	client   *http.Client
}

func NewEmailService(apiKey, fromAddr string) *EmailService {
	if apiKey == "" {
		apiKey = os.Getenv("RESEND_API_KEY")
	}
	if fromAddr == "" {
		fromAddr = os.Getenv("RESEND_FROM_EMAIL")
	}
	return &EmailService{
		apiKey:   apiKey,
		fromAddr: fromAddr,
		client:   &http.Client{Timeout: 10 * time.Second},
	}
}

type resendEmailRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Html    string   `json:"html"`
}

type resendEmailResponse struct {
	Id string `json:"id"`
}

func (s *EmailService) Send(to, subject, html string) (string, error) {
	if s.apiKey == "" || s.fromAddr == "" {
		return "", fmt.Errorf("email service not configured")
	}
	payload := resendEmailRequest{
		From:    s.fromAddr,
		To:      []string{to},
		Subject: subject,
		Html:    html,
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", "https://api.resend.com/emails", bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("resend error: status %d", resp.StatusCode)
	}
	var out resendEmailResponse
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out.Id, nil
}

// RenderShipmentStatusHTML builds a minimal HTML for shipment status updates
func (s *EmailService) RenderShipmentStatusHTML(brand, trackingNumber, status, summary, footer string) string {
	if brand == "" {
		brand = "FD Tracking"
	}
	return fmt.Sprintf(`
		<div style="font-family:Segoe UI,Arial,sans-serif;max-width:600px;margin:auto;padding:24px;border:1px solid #eee;border-radius:10px">
		  <h2 style="margin:0 0 8px 0">%s</h2>
		  <p style="color:#555;margin:0 0 16px 0">Update for tracking <strong>%s</strong></p>
		  <div style="padding:12px 16px;background:#f5f5f7;border-radius:8px;margin-bottom:16px">
		    <strong>Status:</strong> %s
		  </div>
		  <div style="color:#333;margin-bottom:16px">%s</div>
		  <hr style="border:none;border-top:1px solid #eee;margin:16px 0"/>
		  <div style="color:#777;font-size:12px">%s</div>
		</div>
	`, brand, trackingNumber, status, summary, footer)
}
