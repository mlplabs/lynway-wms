package v1

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/pkg/dto"
	"rsc.io/qr"
)

const secretSalt = "salt_qr"

// getSystemInfo godoc
//
//	@Summary		Получить системную информацию и настройки авторизации
//	@Description	Возвращает версию API, текущий режим авторизации (none, local, external) и необходимость ввода пароля при входе.
//	@Tags			system
//	@Produce		json
//	@Success		200	{object}	object{data=dto.SystemInfoResponse}
//	@Router			/api/v1/system/info [get]
func (h *ServiceHandler) getSystemInfo(w http.ResponseWriter, r *http.Request) (any, error) {
	si := h.service.GetSystemInfo()
	connectURI := buildConnectURI(r, si.PublicURL, si.InstanceName, si.Audience)

	return &dto.SystemInfoResponse{
		Version:         si.Version,
		DefaultLang:     si.DefaultLang,
		DefaultTheme:    si.DefaultTheme,
		AuthMode:        si.AuthMode,
		RequirePassword: si.RequirePassword,
		InstanceName:    si.InstanceName,
		Audience:        si.Audience,
		CarryEnabled:    si.CarryEnabled,
		ConnectURI:      connectURI,
	}, nil
}

// getSystemConnectQR godoc
//
//	@Summary		Получить PNG QR-код для быстрого подключения
//	@Description	Генерирует PNG-изображение QR-кода со строкой подключения `wms://connect?url=...&name=...&aud=...`.
//	@Tags			system
//	@Produce		png
//	@Param			scale	query		int		false	"Масштаб (пикселей на модуль QR, 2..20, по умолчанию 8)"
//	@Success		200		{file}		binary	"PNG изображение QR-кода"
//	@Router			/api/v1/system/connect-qr [get]
func (h *ServiceHandler) getSystemConnectQR(w http.ResponseWriter, r *http.Request) {
	scale := 8

	if rawScale := r.URL.Query().Get("scale"); rawScale != "" {
		parsed, err := strconv.Atoi(rawScale)
		if err != nil || parsed < 2 || parsed > 20 {
			errBadReq := pkgErr.NewBadRequest(fmt.Errorf("scale must be between 2 and 20"))
			http.Error(w, errBadReq.Error(), http.StatusBadRequest)
			return
		}

		scale = parsed
	}

	si := h.service.GetSystemInfo()
	connectURI := buildConnectURI(r, si.PublicURL, si.InstanceName, si.Audience)

	code, err := qr.Encode(connectURI, qr.M)
	if err != nil {
		http.Error(w, "failed to generate qr code", http.StatusInternalServerError)
		return
	}

	code.Scale = scale

	pngBytes := code.PNG()

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pngBytes)
}

func buildConnectURI(r *http.Request, publicURL, instanceName, audience string) string {
	baseURL := strings.TrimRight(strings.TrimSpace(publicURL), "/")

	if baseURL == "" {
		scheme := "http"

		if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
			first, _, _ := strings.Cut(proto, ",")
			scheme = strings.TrimSpace(first)
		} else if r.TLS != nil {
			scheme = "https"
		}

		host := r.Header.Get("X-Forwarded-Host")
		if host == "" {
			host = r.Host
		}

		baseURL = scheme + "://" + host
	}

	// Очищаем пробелы у параметров, чтобы хэш совпадал с клиентом
	cleanName := strings.TrimSpace(instanceName)
	cleanAud := strings.TrimSpace(audience)

	// Считаем хэш от всех полей (даже если name или aud пустые)
	raw := fmt.Sprintf("%s|%s|%s|%s", baseURL, cleanName, cleanAud, secretSalt)
	hash := sha256.Sum256([]byte(raw))
	sig := hex.EncodeToString(hash[:])[:8]

	q := url.Values{}
	q.Set("sig", sig)

	q.Set("url", baseURL)

	if cleanName != "" {
		q.Set("name", cleanName)
	}

	if cleanAud != "" {
		q.Set("aud", cleanAud)
	}

	return "wms://connect?" + q.Encode()
}
