package uta

import (
	"context"
	"io"
	"strconv"
	"time"

	"github.com/UnipayFI/go-bitget/request"
)

// P2PChatMessageType enumerates the message and attachment types used by the
// P2P order chat endpoints.
type P2PChatMessageType string

const (
	P2PChatMessageTypeText  P2PChatMessageType = "text"
	P2PChatMessageTypeImage P2PChatMessageType = "image"
	P2PChatMessageTypePDF   P2PChatMessageType = "pdf"
	P2PChatMessageTypeVideo P2PChatMessageType = "video"
)

// GetP2PChatListService -- GET /api/v3/p2p/chat-list (UTA P2P read)
//
// Lists P2P order chats ordered by most recent message first. The default range
// is the last 30 days (up to 30 days per query within the last 90 days; out-of-
// range requests return 60070). Only main accounts of Advanced merchants or
// higher are eligible (60051). Sensitive response data is encrypted with the
// merchant's configured P2P chat public key.
type GetP2PChatListService struct {
	c      *UTAClient
	params map[string]string
}

func (c *UTAClient) NewGetP2PChatListService() *GetP2PChatListService {
	return &GetP2PChatListService{c: c, params: map[string]string{}}
}

// SetStartTime sets the start of the last-message time window.
func (s *GetP2PChatListService) SetStartTime(t time.Time) *GetP2PChatListService {
	s.params["startTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetEndTime sets the end of the last-message time window.
func (s *GetP2PChatListService) SetEndTime(t time.Time) *GetP2PChatListService {
	s.params["endTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetLimit sets the number of results per page (default 10, max 50).
func (s *GetP2PChatListService) SetLimit(limit string) *GetP2PChatListService {
	s.params["limit"] = limit
	return s
}

// SetCursor pages on: pass the cursor returned by the previous response.
func (s *GetP2PChatListService) SetCursor(cursor string) *GetP2PChatListService {
	s.params["cursor"] = cursor
	return s
}

func (s *GetP2PChatListService) Do(ctx context.Context) (*P2PChatList, error) {
	req := request.Get(ctx, s.c, "/api/v3/p2p/chat-list", s.params).WithSign()
	return request.Do[P2PChatList](req)
}

type P2PChatList struct {
	Items  []P2PChat `json:"items"`
	Cursor string    `json:"cursor"`
}

// P2PChat is a single order chat entry with its unread count.
type P2PChat struct {
	OrderID      string `json:"orderId"`
	Side         Side   `json:"side"`
	OrderStatus  string `json:"orderStatus"` // pending_payment, pending_release, completed, cancelled, in_appeal
	Counterparty string `json:"counterparty"`
	UnreadCount  int    `json:"unreadCount"`
}

// GetP2PChatMessagesService -- GET /api/v3/p2p/chat-messages (UTA P2P read)
//
// Retrieves messages in descending msgId order for an order (orders older than
// 90 days return 60080). The default range is the last 30 days (up to 30 days
// per query within the last 90 days; otherwise 60070). Only main accounts of
// Advanced merchants or higher are eligible (60051).
type GetP2PChatMessagesService struct {
	c      *UTAClient
	params map[string]string
}

func (c *UTAClient) NewGetP2PChatMessagesService(orderID string) *GetP2PChatMessagesService {
	return &GetP2PChatMessagesService{c: c, params: map[string]string{"orderId": orderID}}
}

// SetStartTime filters messages with createdTime at or after t (inclusive).
func (s *GetP2PChatMessagesService) SetStartTime(t time.Time) *GetP2PChatMessagesService {
	s.params["startTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetEndTime filters messages with createdTime at or before t.
func (s *GetP2PChatMessagesService) SetEndTime(t time.Time) *GetP2PChatMessagesService {
	s.params["endTime"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetLimit sets the number of results per page (default 10, max 50).
func (s *GetP2PChatMessagesService) SetLimit(limit string) *GetP2PChatMessagesService {
	s.params["limit"] = limit
	return s
}

// SetCursor pages on: pass the cursor returned by the previous response.
func (s *GetP2PChatMessagesService) SetCursor(cursor string) *GetP2PChatMessagesService {
	s.params["cursor"] = cursor
	return s
}

func (s *GetP2PChatMessagesService) Do(ctx context.Context) (*P2PChatMessages, error) {
	req := request.Get(ctx, s.c, "/api/v3/p2p/chat-messages", s.params).WithSign()
	return request.Do[P2PChatMessages](req)
}

type P2PChatMessages struct {
	List   []P2PChatMessage `json:"list"`
	Cursor string           `json:"cursor"`
}

// P2PChatMessage is a single message in a P2P order chat.
type P2PChatMessage struct {
	MsgID          string    `json:"msgId"`
	OrderID        string    `json:"orderId"`
	ContentSource  int       `json:"contentSource"` // 1: buyer, 2: seller, 3: customer support
	SenderNickName string    `json:"senderNickName"`
	SelfFlag       string    `json:"selfFlag"`    // yes, no
	ContentType    int       `json:"contentType"` // 1: text, 2: image, 3: video, 4: PDF
	Content        string    `json:"content"`     // text or 1-hour signed attachment URL
	CreatedTime    time.Time `json:"createdTime,format:unixmilli"`
}

// UploadP2PChatFileService -- POST /api/v3/p2p/upload-file (UTA P2P read & write)
//
// Uploads an image (JPG/JPEG/PNG, max 5 MB), PDF (max 5 MB), or MP4 video
// (max 10 MB) as multipart/form-data for a P2P order chat. fileName must
// include the file extension (invalid type/size returns 60076). The order must
// be pending_payment, pending_release, or in_appeal (otherwise 60073). The
// uploaded file is bound to the UID and order for 24 hours; pass the returned
// FileType and FilePath to SendP2PChatMessageService.
type UploadP2PChatFileService struct {
	c        *UTAClient
	orderID  string
	fileName string
	file     io.Reader
}

func (c *UTAClient) NewUploadP2PChatFileService(orderID, fileName string, file io.Reader) *UploadP2PChatFileService {
	return &UploadP2PChatFileService{
		c:        c,
		orderID:  orderID,
		fileName: fileName,
		file:     file,
	}
}

func (s *UploadP2PChatFileService) Do(ctx context.Context) (*P2PUploadedFile, error) {
	fields := map[string]string{"orderId": s.orderID}
	req := request.PostMultipart(ctx, s.c, "/api/v3/p2p/upload-file", fields, "file", s.fileName, s.file).WithSign()
	return request.Do[P2PUploadedFile](req)
}

// P2PUploadedFile is the uploaded attachment reference to pass to chat-send.
type P2PUploadedFile struct {
	FilePath string             `json:"filePath"`
	FileType P2PChatMessageType `json:"fileType"` // image, pdf, video
}

// DownloadP2PFileService -- GET /api/v3/p2p/download-file (UTA P2P read)
//
// Returns a signed download URL (valid for 10 minutes, fetched via plain HTTP
// GET without API signature headers) for a chat attachment (by msgId) or a
// payment QR code (by paymentUrl). Only main accounts of Advanced merchants or
// higher are eligible (60051).
type DownloadP2PFileService struct {
	c      *UTAClient
	params map[string]string
}

func (c *UTAClient) NewDownloadP2PFileService(orderID string) *DownloadP2PFileService {
	return &DownloadP2PFileService{c: c, params: map[string]string{"orderId": orderID}}
}

// SetMsgID requests a download URL for a chat attachment by its message ID.
func (s *DownloadP2PFileService) SetMsgID(msgID string) *DownloadP2PFileService {
	s.params["msgId"] = msgID
	return s
}

// SetPaymentURL requests a download URL for a payment file such as a QR code.
func (s *DownloadP2PFileService) SetPaymentURL(paymentURL string) *DownloadP2PFileService {
	s.params["paymentUrl"] = paymentURL
	return s
}

func (s *DownloadP2PFileService) Do(ctx context.Context) (*P2PDownloadFile, error) {
	req := request.Get(ctx, s.c, "/api/v3/p2p/download-file", s.params).WithSign()
	return request.Do[P2PDownloadFile](req)
}

// P2PDownloadFile holds metadata and a 10-minute signed URL for a P2P file.
type P2PDownloadFile struct {
	OrderID     string             `json:"orderId"`
	FileType    P2PChatMessageType `json:"fileType"` // image, pdf, video
	FileName    string             `json:"fileName"`
	FileSize    string             `json:"fileSize"` // bytes
	DownloadURL string             `json:"downloadUrl"`
}

// SendP2PChatMessageService -- POST /api/v3/p2p/chat-send (UTA P2P read & write)
//
// Sends text (1-1,000 characters; otherwise 60075) or an uploaded attachment
// (passing fileType as msgType and filePath as content) in an order chat. Up to
// 60 messages per order in 5 minutes (exceeding returns 60079). The order must
// be pending_payment, pending_release, or in_appeal (otherwise 60073). Content
// risk-control rejections return 60078. Only main accounts of Advanced
// merchants or higher are eligible (60051).
type SendP2PChatMessageService struct {
	c    *UTAClient
	body map[string]any
}

func (c *UTAClient) NewSendP2PChatMessageService(orderID string, msgType P2PChatMessageType, content string) *SendP2PChatMessageService {
	return &SendP2PChatMessageService{
		c: c,
		body: map[string]any{
			"orderId": orderID,
			"msgType": string(msgType),
			"content": content,
		},
	}
}

// SetClientRequestID sets an alphanumeric deduplication ID (max 32 chars,
// unique per UID for 24 hours).
func (s *SendP2PChatMessageService) SetClientRequestID(id string) *SendP2PChatMessageService {
	s.body["clientRequestId"] = id
	return s
}

func (s *SendP2PChatMessageService) Do(ctx context.Context) (*P2PChatSendResult, error) {
	req := request.Post(ctx, s.c, "/api/v3/p2p/chat-send", s.body).WithSign()
	return request.Do[P2PChatSendResult](req)
}

// P2PChatSendResult is the acknowledgement returned after sending a chat message.
type P2PChatSendResult struct {
	MsgID           string    `json:"msgId"`
	OrderID         string    `json:"orderId"`
	ClientRequestID string    `json:"clientRequestId"`
	CreatedTime     time.Time `json:"createdTime,format:unixmilli"`
}

// MarkP2PChatReadService -- POST /api/v3/p2p/chat-read (UTA P2P read & write)
//
// Marks messages in an order chat through msgId as read (inclusive); works for
// any order status and the read watermark only moves forward. Omit msgId to
// mark through the latest message. Only main accounts of Advanced merchants or
// higher are eligible (60051).
type MarkP2PChatReadService struct {
	c    *UTAClient
	body map[string]any
}

func (c *UTAClient) NewMarkP2PChatReadService(orderID string) *MarkP2PChatReadService {
	return &MarkP2PChatReadService{
		c:    c,
		body: map[string]any{"orderId": orderID},
	}
}

// SetMsgID sets the last message ID to mark as read (inclusive).
func (s *MarkP2PChatReadService) SetMsgID(msgID string) *MarkP2PChatReadService {
	s.body["msgId"] = msgID
	return s
}

func (s *MarkP2PChatReadService) Do(ctx context.Context) (*P2PChatReadResult, error) {
	req := request.Post(ctx, s.c, "/api/v3/p2p/chat-read", s.body).WithSign()
	return request.Do[P2PChatReadResult](req)
}

// P2PChatReadResult reports the updated read watermark and remaining unread count.
type P2PChatReadResult struct {
	ReadUpTo    string `json:"readUpTo"`
	UnreadCount string `json:"unreadCount"`
}
