package ipfs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"time"

	"github.com/ChoKssa/war-asset/internal/xerrors"
)

type Pinata struct {
	APIKey      string
	APISecret   string
	JWT         string
	GatewayBase string // ex: https://domain.mypinata.cloud

	HTTPClient *http.Client
	BaseURL    string // default: https://api.pinata.cloud
}

func NewPinata(apiKey, apiSecret, jwt, gatewayBase string) *Pinata {
	return &Pinata{
		APIKey:      apiKey,
		APISecret:   apiSecret,
		JWT:         jwt,
		GatewayBase: strings.TrimRight(gatewayBase, "/"),
		BaseURL:     "https://api.pinata.cloud",
	}
}

type pinataResp struct {
	IpfsHash  string `json:"IpfsHash"`
	PinSize   int64  `json:"PinSize"`
	Timestamp string `json:"Timestamp"`
}

type pinataErrResp struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func (p *Pinata) client() *http.Client {
	if p.HTTPClient != nil {
		return p.HTTPClient
	}
	return &http.Client{Timeout: 60 * time.Second}
}

func (p *Pinata) authHeaders(h http.Header) {
	if strings.TrimSpace(p.JWT) != "" {
		h.Set("Authorization", "Bearer "+strings.TrimSpace(p.JWT))
		return
	}

	if strings.TrimSpace(p.APIKey) != "" {
		h.Set("pinata_api_key", strings.TrimSpace(p.APIKey))
	}
	if strings.TrimSpace(p.APISecret) != "" {
		h.Set("pinata_secret_api_key", strings.TrimSpace(p.APISecret))
	}
}

func (p *Pinata) ensureAuth() error {
	if strings.TrimSpace(p.JWT) != "" {
		return nil
	}
	if strings.TrimSpace(p.APIKey) != "" && strings.TrimSpace(p.APISecret) != "" {
		return nil
	}
	return xerrors.New(xerrors.ServerErr, "pinata: missing auth (set PINATA_JWT or PINATA_API_KEY+PINATA_API_SECRET)")
}

func (p *Pinata) baseURL() string {
	b := strings.TrimRight(strings.TrimSpace(p.BaseURL), "/")
	if b == "" {
		return "https://api.pinata.cloud"
	}
	return b
}

func (p *Pinata) do(ctx context.Context, method, url string, body io.Reader, contentType string) ([]byte, int, error) {
	if err := p.ensureAuth(); err != nil {
		return nil, 0, err
	}

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, 0, err
	}
	p.authHeaders(req.Header)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := p.client().Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return b, resp.StatusCode, nil
}

func (p *Pinata) parseCID(respBody []byte, status int) (string, error) {
	if status < 200 || status >= 300 {
		var er pinataErrResp
		_ = json.Unmarshal(respBody, &er)
		msg := strings.TrimSpace(er.Message)
		if msg == "" {
			msg = strings.TrimSpace(er.Error)
		}
		if msg == "" {
			msg = strings.TrimSpace(string(respBody))
		}
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", status)
		}
		return "", fmt.Errorf("pinata: request failed: %s", msg)
	}

	var pr pinataResp
	if err := json.Unmarshal(respBody, &pr); err != nil {
		return "", fmt.Errorf("pinata: decode response: %w", err)
	}
	if strings.TrimSpace(pr.IpfsHash) == "" {
		return "", errors.New("pinata: empty IpfsHash in response")
	}
	return pr.IpfsHash, nil
}

func (p *Pinata) UploadFile(ctx context.Context, name, contentType string, r io.Reader) (string, error) {
	if strings.TrimSpace(name) == "" {
		name = "file"
	}
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/octet-stream"
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, strings.ReplaceAll(name, `"`, `\\"`)))
	h.Set("Content-Type", contentType)
	fw, err := mw.CreatePart(h)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(fw, r); err != nil {
		return "", err
	}

	if err := mw.Close(); err != nil {
		return "", err
	}

	url := p.baseURL() + "/pinning/pinFileToIPFS"
	b, status, err := p.do(ctx, http.MethodPost, url, &buf, mw.FormDataContentType())
	if err != nil {
		return "", err
	}
	return p.parseCID(b, status)
}

func (p *Pinata) UploadJSON(ctx context.Context, name string, v any) (cid string, err error) {
	var body any = v
	if strings.TrimSpace(name) != "" {
		body = map[string]any{
			"pinataContent": v,
			"pinataMetadata": map[string]string{
				"name": strings.TrimSpace(name),
			},
		}
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	url := p.baseURL() + "/pinning/pinJSONToIPFS"
	b, status, err := p.do(ctx, http.MethodPost, url, bytes.NewReader(payload), "application/json")
	if err != nil {
		return "", err
	}
	return p.parseCID(b, status)
}

func (p *Pinata) CIDToTokenURI(cid string) string {
	return "ipfs://" + cid
}

func (p *Pinata) CIDToHTTPURL(cid string) string {
	gb := strings.TrimRight(p.GatewayBase, "/")
	if gb == "" {
		gb = "https://gateway.pinata.cloud"
	}
	return gb + "/ipfs/" + cid
}
