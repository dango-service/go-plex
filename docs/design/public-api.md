# Public API Contract  -  go-plex

Public interface contract and signatures for `go-plex`.

---

## 1. Client Constructor & Options

```go
type Client struct {
    Library   *LibraryService
    Status    *StatusService
    Discovery *DiscoveryService
    Auth      *AuthService
}

func (c *Client) SetToken(token string)

func NewClient(baseURL, token string, opts ...ClientOption) *Client

type ClientOption func(*Client)

func WithHTTPClient(httpClient *http.Client) ClientOption
func WithClientIdentifier(clientID string) ClientOption
func WithMaxBodyBytes(maxBytes int64) ClientOption
func WithPinsURL(rawURL string) ClientOption
```

---

## 2. Service Signatures

### LibraryService
```go
func (s *LibraryService) GetSections(ctx context.Context) ([]Section, *Response, error)
func (s *LibraryService) GetSectionItems(ctx context.Context, sectionKey string) ([]MetadataItem, *Response, error)
func (s *LibraryService) GetMetadata(ctx context.Context, ratingKey string) (*MetadataItem, *Response, error)
func (s *LibraryService) GetAllLeaves(ctx context.Context, ratingKey string) ([]MetadataItem, *Response, error)
```

### StatusService
```go
func (s *StatusService) GetSessions(ctx context.Context) ([]SessionItem, *Response, error)
func (s *StatusService) GetHistory(ctx context.Context, minViewedAt int64) ([]HistoryItem, *Response, error)
```

### DiscoveryService
```go
func (s *DiscoveryService) DiscoverServers(ctx context.Context, token string) ([]ServerDevice, error)
```

### AuthService (Plex OAuth PIN Flow)
```go
func (s *AuthService) CreatePIN(ctx context.Context) (*PIN, error)
func (s *AuthService) CheckPIN(ctx context.Context, pinID int64) (*PIN, error)
func (p *PIN) IsClaimed() bool
func (p *PIN) IsExpired() bool
func (p *PIN) AuthURL() string
```

### Webhook Parser
```go
func ParseWebhook(r *http.Request) (*WebhookPayload, error)
```


## Account Watchlist Service

`Client.Watchlist` is independent of the PMS base URL. It reads the authenticated
account owner's universal list from `DefaultWatchlistURL` using the token header.
The caller must verify the selected account/profile before importing the result.

```go
func (s *WatchlistService) Get(ctx context.Context, start, limit int) (*WatchlistPage, error)
func WithWatchlistURL(rawURL string) ClientOption

type WatchlistPage struct {
    Items []MetadataItem
    Total int
    Size  int
}
```

The optional endpoint override is intended for local `httptest` fixtures.
Requests include GUIDs, external media and collections. Paging uses the native
container start/size headers. The client preserves opaque metadata identifiers,
rejects missing envelopes and invalid pagination, bounds streaming JSON by the
configured body budget and refuses redirects carrying account credentials.
Non-success status remains inspectable through `ErrorResponse` and its sentinels.
No list mutation, account selection or application synchronization policy lives
in this service.
