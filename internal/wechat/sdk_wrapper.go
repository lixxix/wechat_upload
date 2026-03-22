package wechat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"wechat_upload/internal/config"

	"github.com/silenceper/wechat/v2"
	"github.com/silenceper/wechat/v2/cache"
	"github.com/silenceper/wechat/v2/officialaccount"
	wcConfig "github.com/silenceper/wechat/v2/officialaccount/config"
	officialaccountDraft "github.com/silenceper/wechat/v2/officialaccount/draft"
	officialaccountMaterial "github.com/silenceper/wechat/v2/officialaccount/material"
)

// SDKClient SDK 客户端包装
type SDKClient struct {
	wc          *wechat.Wechat
	officialAcc *officialaccount.OfficialAccount
	ctx         context.Context
}

// NewSDKClient 创建 SDK 客户端
func NewSDKClient(cfg *config.Config) (*SDKClient, error) {
	// 创建微信实例
	wc := wechat.NewWechat()

	// 设置缓存 - 使用内存缓存
	cacheInstance := cache.NewMemory()

	// 配置公众号
	officialAccountCfg := &wcConfig.Config{
		AppID:     cfg.WeChat.AppID,
		AppSecret: cfg.WeChat.Secret,
		Cache:     cacheInstance,
	}

	// 获取公众号实例
	officialAcc := wc.GetOfficialAccount(officialAccountCfg)

	// 创建上下文
	ctx := context.Background()

	return &SDKClient{
		wc:          wc,
		officialAcc: officialAcc,
		ctx:         ctx,
	}, nil
}

// NewSDKClientWithCredentials 使用指定凭证创建 SDK 客户端
func NewSDKClientWithCredentials(appID, appSecret string) (*SDKClient, error) {
	// 创建微信实例
	wc := wechat.NewWechat()

	// 设置缓存 - 使用内存缓存
	cacheInstance := cache.NewMemory()

	// 配置公众号
	officialAccountCfg := &wcConfig.Config{
		AppID:     appID,
		AppSecret: appSecret,
		Cache:     cacheInstance,
	}

	// 获取公众号实例
	officialAcc := wc.GetOfficialAccount(officialAccountCfg)

	// 创建上下文
	ctx := context.Background()

	return &SDKClient{
		wc:          wc,
		officialAcc: officialAcc,
		ctx:         ctx,
	}, nil
}

// GetAccessToken 获取 access_token
func (c *SDKClient) GetAccessToken() (string, error) {
	// SDK 自动处理 token 获取和缓存
	return c.officialAcc.GetAccessToken()
}

// AddDraft 新增草稿
func (c *SDKClient) AddDraft(articles []Article) (*DraftAddResponse, error) {
	// 获取 draft 客户端
	draftClient := c.officialAcc.GetDraft()

	// 转换 Article 到 SDK Article
	sdkArticles := make([]*officialaccountDraft.Article, len(articles))
	for i, article := range articles {
		sdkArticles[i] = &officialaccountDraft.Article{
			Title:              article.Title,
			Author:             article.Author,
			Digest:             article.Digest,
			Content:            article.Content,
			ContentSourceURL:   article.ContentSourceURL,
			ThumbMediaID:       article.ThumbMediaID,
			NeedOpenComment:    uint(article.NeedOpenComment),
			OnlyFansCanComment: uint(article.OnlyFansCanComment),
		}
	}

	mediaID, err := draftClient.AddDraft(sdkArticles)
	if err != nil {
		return nil, fmt.Errorf("SDK error: %w", err)
	}

	return &DraftAddResponse{MediaID: mediaID}, nil
}

// UpdateDraft 更新草稿
func (c *SDKClient) UpdateDraft(mediaID string, index int, article *Article) (*DraftUpdateResponse, error) {
	// 获取 draft 客户端
	draftClient := c.officialAcc.GetDraft()

	sdkArticle := &officialaccountDraft.Article{
		Title:              article.Title,
		Author:             article.Author,
		Digest:             article.Digest,
		Content:            article.Content,
		ContentSourceURL:   article.ContentSourceURL,
		ThumbMediaID:       article.ThumbMediaID,
		NeedOpenComment:    uint(article.NeedOpenComment),
		OnlyFansCanComment: uint(article.OnlyFansCanComment),
	}

	err := draftClient.UpdateDraft(sdkArticle, mediaID, uint(index))
	if err != nil {
		return nil, fmt.Errorf("SDK error: %w", err)
	}

	return &DraftUpdateResponse{ErrCode: 0, ErrMsg: "ok"}, nil
}

// DeleteDraft 删除草稿
func (c *SDKClient) DeleteDraft(mediaID string) (*DraftDeleteResponse, error) {
	// 获取 draft 客户端
	draftClient := c.officialAcc.GetDraft()

	err := draftClient.DeleteDraft(mediaID)
	if err != nil {
		return nil, fmt.Errorf("SDK error: %w", err)
	}

	return &DraftDeleteResponse{ErrCode: 0, ErrMsg: "ok"}, nil
}

// BatchGetDraft 批量获取草稿列表
func (c *SDKClient) BatchGetDraft(offset, count, noContent int) (*DraftListResponse, error) {
	// 获取 draft 客户端
	draftClient := c.officialAcc.GetDraft()

	list, err := draftClient.PaginateDraft(int64(offset), int64(count), noContent == 1)
	if err != nil {
		return nil, fmt.Errorf("SDK error: %w", err)
	}

	// 转换 SDK 响应到我们的响应格式
	items := make([]DraftListItem, len(list.Item))
	for i, item := range list.Item {
		var content *NewsContent
		if item.Content.NewsItem != nil {
			newsItems := make([]NewsItem, len(item.Content.NewsItem))
			for j, newsItem := range item.Content.NewsItem {
				newsItems[j] = NewsItem{
					Title:              newsItem.Title,
					Author:             newsItem.Author,
					Digest:             newsItem.Digest,
					Content:            newsItem.Content,
					ContentSourceURL:   newsItem.ContentSourceURL,
					ThumbMediaID:       newsItem.ThumbMediaID,
					ShowCoverPic:       int(newsItem.ShowCoverPic),
					NeedOpenComment:    int(newsItem.NeedOpenComment),
					OnlyFansCanComment: int(newsItem.OnlyFansCanComment),
				}
			}
			content = &NewsContent{NewsItem: newsItems}
		}

		items[i] = DraftListItem{
			MediaID:    item.MediaID,
			Content:    content,
			UpdateTime: item.UpdateTime,
		}
	}

	return &DraftListResponse{
		TotalCount: int(list.TotalCount),
		ItemCount:  int(list.ItemCount),
		Item:       items,
	}, nil
}

// GetDraft 获取草稿详情
func (c *SDKClient) GetDraft(mediaID string) (*DraftGetResponse, error) {
	// 获取 draft 客户端
	draftClient := c.officialAcc.GetDraft()

	articles, err := draftClient.GetDraft(mediaID)
	if err != nil {
		return nil, fmt.Errorf("SDK error: %w", err)
	}

	// 转换 SDK Article 到我们的 Article
	newsItems := make([]Article, len(articles))
	for i, article := range articles {
		newsItems[i] = Article{
			Title:              article.Title,
			Author:             article.Author,
			Digest:             article.Digest,
			Content:            article.Content,
			ContentSourceURL:   article.ContentSourceURL,
			ThumbMediaID:       article.ThumbMediaID,
			NeedOpenComment:    int(article.NeedOpenComment),
			OnlyFansCanComment: int(article.OnlyFansCanComment),
		}
	}

	return &DraftGetResponse{NewsItem: newsItems}, nil
}

// DeleteMaterial 删除永久素材
func (c *SDKClient) DeleteMaterial(mediaID string) (*DeleteMaterialResponse, error) {
	// 获取 material 客户端
	materialClient := c.officialAcc.GetMaterial()

	err := materialClient.DeleteMaterial(mediaID)
	if err != nil {
		return nil, fmt.Errorf("SDK error: %w", err)
	}

	return &DeleteMaterialResponse{ErrCode: 0, ErrMsg: "ok"}, nil
}

// BatchGetMaterial 批量获取永久素材
func (c *SDKClient) BatchGetMaterial(materialType string, offset, count int) (*BatchGetMaterialResponse, error) {
	// 获取 material 客户端
	materialClient := c.officialAcc.GetMaterial()

	var pmt officialaccountMaterial.PermanentMaterialType
	switch materialType {
	case "image":
		pmt = officialaccountMaterial.PermanentMaterialTypeImage
	case "video":
		pmt = officialaccountMaterial.PermanentMaterialTypeVideo
	case "voice":
		pmt = officialaccountMaterial.PermanentMaterialTypeVoice
	case "news":
		pmt = officialaccountMaterial.PermanentMaterialTypeNews
	default:
		return nil, fmt.Errorf("invalid material type: %s", materialType)
	}

	list, err := materialClient.BatchGetMaterial(pmt, int64(offset), int64(count))
	if err != nil {
		return nil, fmt.Errorf("SDK error: %w", err)
	}

	// 转换 SDK 响应到我们的响应格式
	items := make([]MaterialItem, len(list.Item))
	for i, item := range list.Item {
		materialItem := MaterialItem{
			MediaID:    item.MediaID,
			Name:       item.Name,
			UpdateTime: item.UpdateTime,
			URL:        item.URL,
		}

		if item.Content.NewsItem != nil {
			newsItems := make([]NewsItem, len(item.Content.NewsItem))
			for j, newsItem := range item.Content.NewsItem {
				newsItems[j] = NewsItem{
					Title:              newsItem.Title,
					Author:             newsItem.Author,
					Digest:             newsItem.Digest,
					Content:            newsItem.Content,
					ContentSourceURL:   newsItem.ContentSourceURL,
					ThumbMediaID:       newsItem.ThumbMediaID,
					ShowCoverPic:       int(newsItem.ShowCoverPic),
					NeedOpenComment:    0, // SDK 的 material.Article 没有 NeedOpenComment 字段
					OnlyFansCanComment: 0, // SDK 的 material.Article 没有 OnlyFansCanComment 字段
				}
			}
			materialItem.Content = &NewsContent{NewsItem: newsItems}
		}

		items[i] = materialItem
	}

	return &BatchGetMaterialResponse{
		TotalCount: int(list.TotalCount),
		ItemCount:  int(list.ItemCount),
		Item:       items,
	}, nil
}

// AddMaterial 上传永久素材
func (c *SDKClient) AddMaterial(file interface{}, filename string, materialType MaterialType, videoDesc *VideoDescription) (*AddMaterialRequest, error) {
	// 获取 material 客户端
	materialClient := c.officialAcc.GetMaterial()

	// 将 file 转换为 io.Reader
	var reader io.Reader
	switch f := file.(type) {
	case io.Reader:
		reader = f
	default:
		return nil, fmt.Errorf("unsupported file type: %T", file)
	}

	var mediaID, url string
	var err error

	// 根据 SDK 的 MediaType 类型进行转换
	var sdkMediaType officialaccountMaterial.MediaType
	switch materialType {
	case MaterialTypeImage:
		sdkMediaType = officialaccountMaterial.MediaTypeImage
	case MaterialTypeVoice:
		sdkMediaType = officialaccountMaterial.MediaTypeVoice
	case MaterialTypeThumb:
		sdkMediaType = officialaccountMaterial.MediaTypeThumb
	case MaterialTypeVideo:
		sdkMediaType = officialaccountMaterial.MediaTypeVideo
	default:
		return nil, fmt.Errorf("invalid material type: %s", materialType)
	}

	// 视频类型使用 AddVideoFromReader
	if materialType == MaterialTypeVideo {
		if videoDesc == nil {
			return nil, fmt.Errorf("video description is required for video type")
		}
		mediaID, url, err = materialClient.AddVideoFromReader(filename, videoDesc.Title, videoDesc.Introduction, reader)
	} else {
		// 其他类型使用 AddMaterialFromReader
		mediaID, url, err = materialClient.AddMaterialFromReader(sdkMediaType, filename, reader)
	}

	if err != nil {
		return nil, fmt.Errorf("SDK error: %w", err)
	}

	return &AddMaterialRequest{
		MediaID: mediaID,
		URL:     url,
		ErrCode: 0,
		ErrMsg:  "ok",
	}, nil
}

// GetMaterial 获取永久素材
// 对于图文素材返回JSON，其他类型返回二进制内容
func (c *SDKClient) GetMaterial(mediaID string) (*MaterialResponse, error) {
	// 获取 material 客户端
	materialClient := c.officialAcc.GetMaterial()

	// 首先尝试作为图文素材获取
	articles, err := materialClient.GetNews(mediaID)
	if err == nil && len(articles) > 0 {
		// 是图文素材，转换为 JSON 格式返回
		newsItems := make([]NewsItem, len(articles))
		for i, article := range articles {
			newsItems[i] = NewsItem{
				Title:              article.Title,
				Author:             article.Author,
				Digest:             article.Digest,
				Content:            article.Content,
				ContentSourceURL:   article.ContentSourceURL,
				ThumbMediaID:       article.ThumbMediaID,
				ShowCoverPic:       article.ShowCoverPic,
				URL:                article.URL,
				ThumbURL:           article.ThumbURL,
				NeedOpenComment:    0,
				OnlyFansCanComment: 0,
			}
		}

		respData := map[string]interface{}{
			"news_item": newsItems,
		}
		jsonData, _ := json.Marshal(respData)

		return &MaterialResponse{
			StatusCode: 200,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       jsonData,
			IsBinary:   false,
		}, nil
	}

	// 如果获取图文失败，尝试获取二进制素材（图片/语音/缩略图）
	// SDK 没有直接提供获取二进制素材的方法，需要手动调用 API
	accessToken, err := c.GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("获取access_token失败: %w", err)
	}

	url := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/material/get_material?access_token=%s", accessToken)

	reqBody := map[string]string{"media_id": mediaID}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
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
		IsBinary:   resp.Header.Get("Content-Type") != "application/json" && resp.Header.Get("Content-Type") != "text/plain",
	}, nil
}
