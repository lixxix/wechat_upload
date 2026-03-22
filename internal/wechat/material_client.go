package wechat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

// MaterialClient 素材管理客户端
type MaterialClient struct {
	tokenManager *TokenManager
	baseURL      string
}

// NewMaterialClient 创建素材客户端
func NewMaterialClient(tokenManager *TokenManager, baseURL string) *MaterialClient {
	return &MaterialClient{
		tokenManager: tokenManager,
		baseURL:      baseURL,
	}
}

// MaterialType 素材类型
type MaterialType string

const (
	MaterialTypeImage MaterialType = "image"
	MaterialTypeVoice MaterialType = "voice"
	MaterialTypeVideo MaterialType = "video"
	MaterialTypeThumb MaterialType = "thumb"
)

// GetMaterialRequest 获取素材请求
type GetMaterialRequest struct {
	MediaID string `json:"media_id"`
}

// GetMaterialResponse 获取素材响应（图文/视频类型）
type GetMaterialResponse struct {
	NewsItem []NewsItem `json:"news_item,omitempty"`
	// 视频素材的响应字段
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	DownURL     string `json:"down_url,omitempty"`
}

// NewsItem 图文素材项
type NewsItem struct {
	Title              string `json:"title"`
	Author             string `json:"author"`
	Digest             string `json:"digest"`
	Content            string `json:"content"`
	ContentSourceURL   string `json:"content_source_url"`
	ThumbMediaID       string `json:"thumb_media_id"`
	ShowCoverPic       int    `json:"show_cover_pic"`
	URL                string `json:"url"`
	ThumbURL           string `json:"thumb_url"`
	NeedOpenComment    int    `json:"need_open_comment"`
	OnlyFansCanComment int    `json:"only_fans_can_comment"`
}

// AddMaterialRequest 上传素材请求
type AddMaterialRequest struct {
	MediaID string `json:"media_id"`
	URL     string `json:"url"`
	ErrCode int    `json:"errcode,omitempty"`
	ErrMsg  string `json:"errmsg,omitempty"`
}

// DeleteMaterialRequest 删除素材请求
type DeleteMaterialRequest struct {
	MediaID string `json:"media_id"`
}

// DeleteMaterialResponse 删除素材响应
type DeleteMaterialResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// VideoDescription 视频素材描述
type VideoDescription struct {
	Title        string `json:"title"`
	Introduction string `json:"introduction"`
}

// BatchGetMaterialRequest 批量获取素材请求
type BatchGetMaterialRequest struct {
	Type   string `json:"type"`
	Offset int    `json:"offset"`
	Count  int    `json:"count"`
}

// BatchGetMaterialResponse 批量获取素材响应
type BatchGetMaterialResponse struct {
	TotalCount int            `json:"total_count"`
	ItemCount  int            `json:"item_count"`
	Item       []MaterialItem `json:"item"`
	ErrCode    int            `json:"errcode,omitempty"`
	ErrMsg     string         `json:"errmsg,omitempty"`
}

// MaterialItem 素材项
type MaterialItem struct {
	MediaID    string       `json:"media_id"`
	Name       string       `json:"name,omitempty"`
	UpdateTime int64        `json:"update_time"`
	URL        string       `json:"url,omitempty"`
	Content    *NewsContent `json:"content,omitempty"`
}

// NewsContent 图文消息内容
type NewsContent struct {
	NewsItem []NewsItem `json:"news_item"`
}

// GetMaterial 获取永久素材
// 对于图文/视频素材返回JSON，其他类型返回二进制内容
func (mc *MaterialClient) GetMaterial(mediaID string) (*MaterialResponse, error) {
	accessToken, err := mc.tokenManager.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %w", err)
	}

	url := fmt.Sprintf("%s/cgi-bin/material/get_material?access_token=%s", mc.baseURL, accessToken)

	reqBody := GetMaterialRequest{MediaID: mediaID}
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

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 检查是否是错误响应
	var errResp struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.ErrCode != 0 {
		return nil, fmt.Errorf("微信API返回错误: [%d] %s", errResp.ErrCode, errResp.ErrMsg)
	}

	return &MaterialResponse{
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
		Body:       body,
		IsBinary:   resp.Header.Get("Content-Type") != "application/json",
	}, nil
}

// MaterialResponse 素材响应
type MaterialResponse struct {
	StatusCode int
	Header     http.Header
	Body       []byte
	IsBinary   bool
}

// AddMaterial 上传永久素材
func (mc *MaterialClient) AddMaterial(file io.Reader, filename string, materialType MaterialType, videoDesc *VideoDescription) (*AddMaterialRequest, error) {
	accessToken, err := mc.tokenManager.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %w", err)
	}

	url := fmt.Sprintf("%s/cgi-bin/material/add_material?access_token=%s&type=%s", mc.baseURL, accessToken, materialType)

	// 创建multipart form
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// 添加文件
	part, err := writer.CreateFormFile("media", filename)
	if err != nil {
		return nil, fmt.Errorf("创建form文件字段失败: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("写入文件数据失败: %w", err)
	}

	// 如果是视频类型，添加description字段
	if materialType == MaterialTypeVideo && videoDesc != nil {
		descJSON, _ := json.Marshal(videoDesc)
		writer.WriteField("description", string(descJSON))
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("关闭multipart writer失败: %w", err)
	}

	client := &http.Client{
		Timeout: 120 * time.Second,
	}

	resp, err := client.Post(url, writer.FormDataContentType(), body)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result AddMaterialRequest
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return &result, fmt.Errorf("微信API返回错误: [%d] %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}

// DeleteMaterial 删除永久素材
func (mc *MaterialClient) DeleteMaterial(mediaID string) (*DeleteMaterialResponse, error) {
	accessToken, err := mc.tokenManager.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %w", err)
	}

	url := fmt.Sprintf("%s/cgi-bin/material/del_material?access_token=%s", mc.baseURL, accessToken)

	reqBody := DeleteMaterialRequest{MediaID: mediaID}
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

	var result DeleteMaterialResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return &result, fmt.Errorf("微信API返回错误: [%d] %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}

// BatchGetMaterial 批量获取永久素材
func (mc *MaterialClient) BatchGetMaterial(materialType string, offset, count int) (*BatchGetMaterialResponse, error) {
	accessToken, err := mc.tokenManager.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %w", err)
	}

	url := fmt.Sprintf("%s/cgi-bin/material/batchget_material?access_token=%s", mc.baseURL, accessToken)

	reqBody := BatchGetMaterialRequest{
		Type:   materialType,
		Offset: offset,
		Count:  count,
	}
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

	if resp.StatusCode != http.StatusOK {
		fmt.Println(resp.StatusCode)
		return nil, fmt.Errorf("微信API返回非200状态码: %d", resp.StatusCode)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result BatchGetMaterialResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return &result, fmt.Errorf("微信API返回错误: [%d] %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}
