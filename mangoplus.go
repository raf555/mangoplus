package mangoplus

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"

	"github.com/raf555/mangoplus/internal/encodingx"
	"github.com/raf555/mangoplus/internal/proto"
	"github.com/raf555/mangoplus/internal/xrand"
	"golang.org/x/net/publicsuffix"

	protopkg "google.golang.org/protobuf/proto"
)

// Client is a wrapper for MangaPlus APIs.
//
// Note: Services do not guarantee all fields are populated, some response fields may be unpopulated / zero value.
// Callers are responsible for handling this appropriately.
type Client struct {
	httpClient *http.Client

	baseURL *url.URL

	userAgent string

	osVersion  string
	appVersion string

	androidID string
	secret    string

	redactErrors bool

	common service

	// Services

	Registration *RegistrationService
	TitleList    *TitleListService
	Title        *TitleService
	Manga        *MangaService
	Comment      *CommentService
	Home         *HomeService
	Settings     *SettingsService
}

type service struct {
	client *Client
}

// NewClient returns a new [Client] configured with the provided [ClientOptionsFunc].
// Default configuration of [Client] is ready to use after [Client.Register] call is successful.
//
// It is recommended to provide secret via [WithSecret] option if you already have it / have already registered it previously.
func NewClient(opts ...ClientOptionsFunc) (*Client, error) {
	co := &clientOptions{}
	for _, opt := range opts {
		if err := opt(co); err != nil {
			return nil, err
		}
	}

	c, err := newClient(co)
	if err != nil {
		return nil, err
	}

	c.bindServices()

	if co.autoRegister {
		_, err = c.Register(co.registCtx)
		if err != nil {
			return nil, fmt.Errorf("mangoplus: auto register: %w", err)
		}
	}

	return c, nil
}

func newClient(opts *clientOptions) (*Client, error) {
	var err error

	c := &Client{}

	if opts.httpClient != nil {
		c.httpClient = opts.httpClient
	} else {
		c.httpClient = &http.Client{}
	}

	if opts.transport != nil {
		c.httpClient.Transport = opts.transport
	}

	if opts.timeout != nil {
		c.httpClient.Timeout = *opts.timeout
	}

	if opts.cookieJar != nil {
		c.httpClient.Jar = opts.cookieJar
	} else if c.httpClient.Jar == nil {
		toples, err := newCookieJar()
		if err != nil {
			return nil, err
		}
		c.httpClient.Jar = toples
	}

	if opts.userAgent != "" {
		c.userAgent = opts.userAgent
	} else {
		c.userAgent = defaultUserAgent
	}

	if opts.osVersion != "" {
		c.osVersion = opts.osVersion
	} else {
		c.osVersion = defaultOSVersion
	}

	if opts.appVersion != "" {
		c.appVersion = opts.appVersion
	} else {
		c.appVersion = defaultAppVersion
	}

	if opts.secret != "" && opts.androidID != "" {
		return nil, errors.New("mangoplus: both secret and androidID can't be provided at the same time")
	}

	if opts.secret != "" {
		c.secret = opts.secret
	} else if opts.androidID != "" {
		c.androidID = opts.androidID
	} else {
		c.androidID, err = xrand.GenerateAndroidID()
		if err != nil {
			return nil, err
		}
	}

	// TODO: maybe base URL option?
	c.baseURL, err = url.Parse(appAPIURL)
	if err != nil {
		return nil, err
	}

	c.redactErrors = opts.redactErrors

	return c, nil
}

func newCookieJar() (*cookiejar.Jar, error) {
	return cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
}

func (c *Client) bindServices() {
	c.common.client = c

	c.Registration = (*RegistrationService)(&c.common)
	c.TitleList = (*TitleListService)(&c.common)
	c.Title = (*TitleService)(&c.common)
	c.Manga = (*MangaService)(&c.common)
	c.Comment = (*CommentService)(&c.common)
	c.Home = (*HomeService)(&c.common)
	c.Settings = (*SettingsService)(&c.common)
}

// CloneWithSecret returns a copy of c that sends its requests as the account owning
// secret, so one registered client can serve many users.
//
// The copy keeps c's configuration and shares its transport and connection
// pool. It gets its own cookie jar, so cookies set for one secret never reach
// another. c itself is not changed, and both clients are safe for concurrent
// use.
//
// opts override the copied configuration: [WithHTTPClient], [WithTransport],
// [WithTimeout], [WithCookieJar], [WithUserAgent], [WithOSVersion],
// [WithAppVersion] and [WithRedactedErrors]. The secret is the argument, so
// [WithSecret], [WithAndroidID] and [WithAutoRegister] return an error.
func (c *Client) CloneWithSecret(secret string, opts ...ClientOptionsFunc) (*Client, error) {
	if secret == "" {
		return nil, errors.New("mangoplus: secret must not be empty")
	}

	co := &clientOptions{}
	for _, opt := range opts {
		if err := opt(co); err != nil {
			return nil, err
		}
	}

	if co.secret != "" || co.androidID != "" || co.autoRegister {
		return nil, errors.New("mangoplus: CloneWithSecret does not accept secret, android ID or auto register options")
	}

	httpClient := *c.httpClient
	if co.httpClient != nil {
		httpClient = *co.httpClient
	}

	if co.transport != nil {
		httpClient.Transport = co.transport
	}

	if co.timeout != nil {
		httpClient.Timeout = *co.timeout
	}

	if co.cookieJar != nil {
		httpClient.Jar = co.cookieJar
	} else {
		jar, err := newCookieJar()
		if err != nil {
			return nil, err
		}
		httpClient.Jar = jar
	}

	cp := *c
	cp.httpClient = &httpClient
	cp.secret = secret
	cp.androidID = ""

	if co.userAgent != "" {
		cp.userAgent = co.userAgent
	}

	if co.osVersion != "" {
		cp.osVersion = co.osVersion
	}

	if co.appVersion != "" {
		cp.appVersion = co.appVersion
	}

	if co.redactErrors {
		cp.redactErrors = true
	}

	cp.bindServices()

	return &cp, nil
}

// CookieJar returns [http.CookieJar] used by [Client].
func (c *Client) CookieJar() http.CookieJar {
	return c.httpClient.Jar
}

// Secret returns secret key used by [Client] for communicating with MangaPlus API.
//
// It may be empty if not registered yet.
func (c *Client) Secret() string {
	return c.secret
}

// Register registers current [Client] to MangaPlus.
// It also sets and returns [Client]'s secret when successfully called.
//
// Register is noop when secret key is already set.
func (c *Client) Register(ctx context.Context) (string, error) {
	if c.secret != "" {
		return c.secret, nil
	}

	deviceToken := encodingx.MD5Hex(c.androidID)
	securityKey := encodingx.MD5Hex(deviceToken + "4Kin9vGg")

	res, err := c.Registration.Register(ctx, deviceToken, securityKey)
	if err != nil {
		return "", err
	}

	c.secret = res.DeviceSecret
	return res.DeviceSecret, nil
}

type requestOptions struct {
	bodyContentType string
	body            io.Reader
	omitSecret      bool
}

type RequestOptionsFunc func(*requestOptions) error

// WithoutSecret instructs [NewRequest] to omit the client secret from the request query params.
func WithoutSecret() RequestOptionsFunc {
	return func(ro *requestOptions) error {
		ro.omitSecret = true
		return nil
	}
}

func WithRequestBody(contentType string, b io.Reader) RequestOptionsFunc {
	return func(ro *requestOptions) error {
		ro.bodyContentType = contentType
		ro.body = b
		return nil
	}
}

// NewRequest creates a new [http.Request] with necessary information attached to it.
// Additional data may be provided via [RequestOptionsFunc] if needed.
//
// If `u` has prefix `/`, it is assumed to be a URL path and part of the [Client] base URL. Otherwise, it'll be treated as-is.
func (c *Client) NewRequest(ctx context.Context, method string, u string, opts ...RequestOptionsFunc) (*http.Request, error) {
	if c.osVersion == "" {
		return nil, errors.New("mangoplus: empty client os version")
	}

	if c.appVersion == "" {
		return nil, errors.New("mangoplus: empty client app version")
	}

	var (
		uri *url.URL
		err error
	)

	uri, err = url.Parse(u)
	if err != nil {
		return nil, err
	}

	if strings.HasPrefix(u, "/") {
		// JoinPath keeps the base URL path (e.g. /api), unlike Parse which replaces it.
		rawQuery := uri.RawQuery
		uri = c.baseURL.JoinPath(uri.Path)
		uri.RawQuery = rawQuery
	}

	reqOpts := &requestOptions{}
	for _, opt := range opts {
		if err = opt(reqOpts); err != nil {
			return nil, err
		}
	}

	q := uri.Query()

	// overwrite with ours
	q.Set("os", "android")
	q.Set("os_ver", c.osVersion)
	q.Set("app_ver", c.appVersion)
	if c.secret != "" && !reqOpts.omitSecret {
		q.Set("secret", c.secret)
	}

	uri.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, method, uri.String(), reqOpts.body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", c.userAgent)
	if reqOpts.body != nil {
		req.Header.Set("Content-Type", reqOpts.bodyContentType)
	}

	return req, nil
}

func (c *Client) rawProtoDo(req *http.Request) (*proto.ApiResponse, error) {
	res, err := c.httpClient.Do(req)
	if err != nil {
		if c.redactErrors {
			return nil, redactURLError(err)
		}
		return nil, err
	}
	defer res.Body.Close()

	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != 200 {
		return nil, &APIError{
			StatusCode: res.StatusCode,
			Headers:    res.Header,
			RawBody:    b,
		}
	}

	var resPb proto.ApiResponse
	err = protopkg.Unmarshal(b, &resPb)
	if err != nil {
		return nil, err
	}

	return &resPb, nil
}

func (c *Client) protoDo(req *http.Request) (*proto.SuccessResult, error) {
	resPb, err := c.rawProtoDo(req)
	if err != nil {
		return nil, err
	}

	errPb := resPb.GetError()
	if errPb != nil {
		return nil, protoErrorFromProto(errPb)
	}

	return resPb.GetSuccess(), nil
}
