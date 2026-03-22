package wechat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// DraftClient 草稿管理客户端
type DraftClient struct {
	tokenManager *TokenManager
	baseURL      string
}

// NewDraftClient 创建草稿客户端
func NewDraftClient(tokenManager *TokenManager, baseURL string) *DraftClient {
	return &DraftClient{
		tokenManager: tokenManager,
		baseURL:      baseURL,
	}
}

// Article 文章结构
type Article struct {
	ArticleType        string       `json:"article_type,omitempty"` // news（图文消息）或 newspic（图片消息）
	Title              string       `json:"title"`                  // 标题，必填
	Author             string       `json:"author,omitempty"`       // 作者，可选
	Digest             string       `json:"digest,omitempty"`       // 摘要，可选
	Content            string       `json:"content"`                // 内容，必填
	ContentSourceURL   string       `json:"content_source_url,omitempty"`
	ThumbMediaID       string       `json:"thumb_media_id,omitempty"`        // 封面图片素材id，news类型必填
	NeedOpenComment    int          `json:"need_open_comment,omitempty"`     // 是否打开评论，0不打开，1打开
	OnlyFansCanComment int          `json:"only_fans_can_comment,omitempty"` // 是否粉丝才可评论
	PicCrop235_1       string       `json:"pic_crop_235_1,omitempty"`        // 封面裁剪2.35:1
	PicCrop1_1         string       `json:"pic_crop_1_1,omitempty"`          // 封面裁剪1:1
	ImageInfo          *ImageInfo   `json:"image_info,omitempty"`            // 图片消息里的图片相关信息
	CoverInfo          *CoverInfo   `json:"cover_info,omitempty"`            // 图片消息的封面信息
	ProductInfo        *ProductInfo `json:"product_info,omitempty"`          // 商品信息
}

// ImageInfo 图片消息里的图片相关信息
type ImageInfo struct {
	ImageList []ImageItem `json:"image_list"` // 图片列表，最多20张
}

// ImageItem 图片项
type ImageItem struct {
	ImageMediaID string `json:"image_media_id"` // 图片素材id
}

// CoverInfo 封面信息
type CoverInfo struct {
	CropPercentList []CropPercent `json:"crop_percent_list,omitempty"` // 封面裁剪信息
}

// CropPercent 裁剪百分比
type CropPercent struct {
	Ratio string `json:"ratio,omitempty"` // 裁剪比例：1_1, 16_9, 2.35_1
	X1    string `json:"x1,omitempty"`    // 左上角x坐标
	Y1    string `json:"y1,omitempty"`    // 左上角y坐标
	X2    string `json:"x2,omitempty"`    // 右下角x坐标
	Y2    string `json:"y2,omitempty"`    // 右下角y坐标
}

// ProductInfo 商品信息
type ProductInfo struct {
	FooterProductInfo *FooterProductInfo `json:"footer_product_info,omitempty"` // 文末插入商品相关信息
}

// FooterProductInfo 文末商品信息
type FooterProductInfo struct {
	ProductKey string `json:"product_key,omitempty"` // 商品key
}

// DraftAddRequest 新增草稿请求
type DraftAddRequest struct {
	Articles []Article `json:"articles"` // 图文素材集合，必填
}

// DraftAddResponse 新增草稿响应
type DraftAddResponse struct {
	MediaID string `json:"media_id"` // 上传后的获取标志
}

// DraftUpdateRequest 更新草稿请求
type DraftUpdateRequest struct {
	MediaID  string   `json:"media_id"` // 要修改的图文消息的id，必填
	Index    int      `json:"index"`    // 要更新的文章位置，第一篇为0，必填
	Articles *Article `json:"articles"` // 图文信息，必填
}

// DraftUpdateResponse 更新草稿响应
type DraftUpdateResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// DraftDeleteRequest 删除草稿请求
type DraftDeleteRequest struct {
	MediaID string `json:"media_id"` // 要删除的草稿的media_id，必填
}

// DraftDeleteResponse 删除草稿响应
type DraftDeleteResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// DraftListRequest 获取草稿列表请求
type DraftListRequest struct {
	Offset    int `json:"offset"`     // 从全部草稿的该偏移位置开始返回，0表示从第一个草稿返回
	Count     int `json:"count"`      // 返回草稿的数量，取值在1到20之间
	NoContent int `json:"no_content"` // 1 表示不返回 content 字段，0 表示正常返回，默认为 0
}

// DraftListResponse 获取草稿列表响应
type DraftListResponse struct {
	TotalCount int             `json:"total_count"` // 草稿素材的总数
	ItemCount  int             `json:"item_count"`  // 本次调用获取的素材的数量
	Item       []DraftListItem `json:"item"`        // 素材列表
	ErrCode    int             `json:"errcode,omitempty"`
	ErrMsg     string          `json:"errmsg,omitempty"`
}

// DraftListItem 草稿列表项
type DraftListItem struct {
	MediaID    string       `json:"media_id"`    // 图文消息的id
	Content    *NewsContent `json:"content"`     // 图文消息内容
	UpdateTime int64        `json:"update_time"` // 图文消息更新时间
}

// DraftGetRequest 获取草稿详情请求
type DraftGetRequest struct {
	MediaID string `json:"media_id"` // 要获取的草稿的media_id，必填
}

// DraftGetResponse 获取草稿详情响应
type DraftGetResponse struct {
	NewsItem []Article `json:"news_item"` // 图文素材列表
	ErrCode  int       `json:"errcode,omitempty"`
	ErrMsg   string    `json:"errmsg,omitempty"`
}

// AddDraft 新增草稿
func (dc *DraftClient) AddDraft(articles []Article) (*DraftAddResponse, error) {
	accessToken, err := dc.tokenManager.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %w", err)
	}

	url := fmt.Sprintf("%s/cgi-bin/draft/add?access_token=%s", dc.baseURL, accessToken)

	reqBody := DraftAddRequest{Articles: articles}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 先尝试解析正常响应
	var result DraftAddResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	// 检查是否是错误响应
	var errResp struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(respBody, &errResp); err == nil && errResp.ErrCode != 0 {
		return &result, fmt.Errorf("微信API返回错误: [%d] %s", errResp.ErrCode, errResp.ErrMsg)
	}

	return &result, nil
}

// UpdateDraft 更新草稿
func (dc *DraftClient) UpdateDraft(mediaID string, index int, article *Article) (*DraftUpdateResponse, error) {
	accessToken, err := dc.tokenManager.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %w", err)
	}

	url := fmt.Sprintf("%s/cgi-bin/draft/update?access_token=%s", dc.baseURL, accessToken)

	reqBody := DraftUpdateRequest{
		MediaID:  mediaID,
		Index:    index,
		Articles: article,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	fmt.Println("jsonStr:", string(jsonData))
	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result DraftUpdateResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return &result, fmt.Errorf("微信API返回错误: [%d] %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}

// DeleteDraft 删除草稿
func (dc *DraftClient) DeleteDraft(mediaID string) (*DraftDeleteResponse, error) {
	accessToken, err := dc.tokenManager.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %w", err)
	}

	url := fmt.Sprintf("%s/cgi-bin/draft/delete?access_token=%s", dc.baseURL, accessToken)

	reqBody := DraftDeleteRequest{MediaID: mediaID}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result DraftDeleteResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return &result, fmt.Errorf("微信API返回错误: [%d] %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}

// BatchGetDraft 获取草稿列表
func (dc *DraftClient) BatchGetDraft(offset, count, noContent int) (*DraftListResponse, error) {
	accessToken, err := dc.tokenManager.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %w", err)
	}

	url := fmt.Sprintf("%s/cgi-bin/draft/batchget?access_token=%s", dc.baseURL, accessToken)

	reqBody := DraftListRequest{
		Offset:    offset,
		Count:     count,
		NoContent: noContent,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("微信API返回非200状态码: %d", resp.StatusCode)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result DraftListResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return &result, fmt.Errorf("微信API返回错误: [%d] %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}

// GetDraft 获取草稿详情
func (dc *DraftClient) GetDraft(mediaID string) (*DraftGetResponse, error) {
	accessToken, err := dc.tokenManager.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %w", err)
	}

	url := fmt.Sprintf("%s/cgi-bin/draft/get?access_token=%s", dc.baseURL, accessToken)

	reqBody := DraftGetRequest{MediaID: mediaID}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("微信API返回非200状态码: %d", resp.StatusCode)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result DraftGetResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return &result, fmt.Errorf("微信API返回错误: [%d] %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}
