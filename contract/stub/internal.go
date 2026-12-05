package stub

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httputil"
	"strconv"
	"strings"
	"time"

	"github.com/whisk-run/contract/webhook"
)

type internal struct {
	stub  *stub
	proxy *httputil.ReverseProxy
}

func newInternal(s *stub) *internal {
	return &internal{stub: s, proxy: httputil.NewSingleHostReverseProxy(s.upstream)}
}

func (i *internal) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s := i.stub
	stripIdentityHeaders(r.Header, r.Header.Get(stubDeliveryMarker) == s.deliveryMarker && s.deliveryMarker != "")
	i.jobHeaders(r)
	reqID := newULID()
	r.Header.Set("X-Whisk-Request-Id", reqID)
	w.Header().Set("X-Whisk-Request-Id", reqID)
	r.Header.Set("X-Whisk-Audience", "service")
	r.Header.Set("X-Whisk-Org", s.orgID)
	caller := "platform"
	if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		if strings.TrimPrefix(auth, "Bearer ") != s.serviceToken {
			writeError(w, r, http.StatusUnauthorized, authRequired("The service token is not valid.", "Send Authorization: Bearer $WHISK_SERVICE_TOKEN, read from the environment at request time."))
			return
		}
		r.Header.Set("X-Whisk-Service-App", s.appID)
		r.Header.Del("Authorization")
		caller = "app " + s.manifest.Name
	}
	rec := &statusRecorder{ResponseWriter: w, status: 200}
	i.proxy.ServeHTTP(rec, r)
	s.logf("internal %s %s -> %d (service, %s) %s", r.Method, r.URL.Path, rec.status, caller, time.Since(start).Round(time.Millisecond))
}

const stubDeliveryMarker = "Whisk-Stub-Delivery"

func stripIdentityHeaders(h http.Header, ownDelivery bool) {
	h.Del(stubDeliveryMarker)
	for name := range h {
		lower := strings.ToLower(name)
		delivery := strings.HasPrefix(lower, "x-whisk-webhook-") || lower == strings.ToLower(webhook.DeliverySignatureHeader)
		if strings.HasPrefix(lower, "x-whisk-") && !(ownDelivery && delivery) {
			h.Del(name)
		}
	}
}

func (i *internal) jobHeaders(r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != i.stub.manifest.Queue.Endpoint {
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	r.ContentLength = int64(len(body))
	var payload struct {
		Ctx struct {
			RunID   string `json:"run_id"`
			Attempt int    `json:"attempt"`
		} `json:"ctx"`
	}
	if json.Unmarshal(body, &payload) == nil && payload.Ctx.RunID != "" {
		r.Header.Set("X-Whisk-Job-Id", payload.Ctx.RunID)
		r.Header.Set("X-Whisk-Job-Attempt", strconv.Itoa(payload.Ctx.Attempt))
	}
}
