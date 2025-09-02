package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-rod/rod"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/xpzouying/xiaohongshu-mcp/browser"
	"github.com/xpzouying/xiaohongshu-mcp/configs"
	"github.com/xpzouying/xiaohongshu-mcp/cookies"
	"github.com/xpzouying/xiaohongshu-mcp/pkg/downloader"
	"github.com/xpzouying/xiaohongshu-mcp/xiaohongshu"
)

// XiaohongshuService 小红书业务服务
type XiaohongshuService struct{}

// NewXiaohongshuService 创建小红书服务实例
func NewXiaohongshuService() *XiaohongshuService {
	return &XiaohongshuService{}
}

// PublishRequest 发布请求
type PublishRequest struct {
	Title   string   `json:"title" binding:"required"`
	Content string   `json:"content" binding:"required"`
	Images  []string `json:"images,omitempty"`
	Video   string   `json:"video,omitempty"`
	Cover   string   `json:"cover,omitempty"`
	Type    string   `json:"type" binding:"required"` // "image" 或 "video"
}

// LoginStatusResponse 登录状态响应
type LoginStatusResponse struct {
	IsLoggedIn bool   `json:"is_logged_in"`
	Username   string `json:"username,omitempty"`
}

// PublishResponse 发布响应
type PublishResponse struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Images  int    `json:"images"`
	Video   string `json:"video,omitempty"`
	Cover   string `json:"cover,omitempty"`
	Type    string `json:"type"`
	Status  string `json:"status"`
	PostID  string `json:"post_id,omitempty"`
}

// FeedsListResponse Feeds列表响应
type FeedsListResponse struct {
	Feeds []xiaohongshu.Feed `json:"feeds"`
	Count int                `json:"count"`
}

// CheckLoginStatus 检查登录状态
func (s *XiaohongshuService) CheckLoginStatus(ctx context.Context) (*LoginStatusResponse, error) {
	b := browser.NewBrowser(configs.IsHeadless())
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	loginAction := xiaohongshu.NewLogin(page)

	isLoggedIn, err := loginAction.CheckLoginStatus(ctx)
	if err != nil {
		return nil, err
	}

	response := &LoginStatusResponse{
		IsLoggedIn: isLoggedIn,
		Username:   configs.Username,
	}

	return response, nil
}

// PublishContent 发布内容
func (s *XiaohongshuService) PublishContent(ctx context.Context, req *PublishRequest) (*PublishResponse, error) {
	logrus.Infof("开始发布内容: 类型=%s, 标题=%s", req.Type, req.Title)

	switch req.Type {
	case "image":
		logrus.Infof("发布图文内容，图片数量=%d", len(req.Images))
		return s.publishImageContent(ctx, req)
	case "video":
		logrus.Infof("发布视频内容，视频路径=%s", req.Video)
		return s.publishVideoContent(ctx, req)
	default:
		logrus.Errorf("不支持的发布类型: %s", req.Type)
		return nil, errors.New("不支持的发布类型，仅支持 'image' 或 'video'")
	}
}

// publishImageContent 发布图文内容
func (s *XiaohongshuService) publishImageContent(ctx context.Context, req *PublishRequest) (*PublishResponse, error) {
	logrus.Info("开始处理图文发布")

	if len(req.Images) == 0 {
		logrus.Error("图片列表为空")
		return nil, errors.New("图片不能为空")
	}

	// 处理图片：下载URL图片或使用本地路径
	logrus.Infof("开始处理图片，数量=%d", len(req.Images))
	imagePaths, err := s.processImages(req.Images)
	if err != nil {
		logrus.Errorf("处理图片失败: %v", err)
		return nil, err
	}
	logrus.Infof("图片处理完成，路径数量=%d", len(imagePaths))

	// 构建发布内容
	content := xiaohongshu.PublishImageContent{
		Title:      req.Title,
		Content:    req.Content,
		ImagePaths: imagePaths,
	}

	logrus.Info("开始执行图文发布到小红书")
	// 执行发布
	if err := s.publishImageContentInternal(ctx, content); err != nil {
		logrus.Errorf("图文发布失败: %v", err)
		return nil, err
	}

	logrus.Info("图文发布成功")
	response := &PublishResponse{
		Title:   req.Title,
		Content: req.Content,
		Images:  len(imagePaths),
		Type:    "image",
		Status:  "发布完成",
	}

	return response, nil
}

// publishVideoContent 发布视频内容
func (s *XiaohongshuService) publishVideoContent(ctx context.Context, req *PublishRequest) (*PublishResponse, error) {
	if req.Video == "" {
		return nil, errors.New("视频路径不能为空")
	}

	// 处理视频文件路径
	videoPath, err := s.processVideoFile(req.Video)
	if err != nil {
		return nil, err
	}

	// 处理封面图片（如果提供）
	var coverPath string
	if req.Cover != "" {
		coverPaths, err := s.processImages([]string{req.Cover})
		if err != nil {
			return nil, err
		}
		if len(coverPaths) > 0 {
			coverPath = coverPaths[0]
		}
	}

	// 构建发布内容
	content := xiaohongshu.PublishVideoContent{
		Title:     req.Title,
		Content:   req.Content,
		VideoPath: videoPath,
		CoverPath: coverPath,
	}

	// 执行发布
	if err := s.publishVideoContentInternal(ctx, content); err != nil {
		return nil, err
	}

	response := &PublishResponse{
		Title:   req.Title,
		Content: req.Content,
		Video:   videoPath,
		Cover:   coverPath,
		Type:    "video",
		Status:  "发布完成",
	}

	return response, nil
}

// processImages 处理图片列表，支持URL下载和本地路径
func (s *XiaohongshuService) processImages(images []string) ([]string, error) {
	processor := downloader.NewImageProcessor()
	return processor.ProcessImages(images)
}

// processVideoFile 处理视频文件路径
func (s *XiaohongshuService) processVideoFile(videoPath string) (string, error) {
	// 如果是URL，需要下载
	if strings.HasPrefix(videoPath, "http://") || strings.HasPrefix(videoPath, "https://") {
		return "", errors.New("暂不支持视频URL下载，请提供本地视频文件路径")
	}

	// 验证本地文件是否存在
	if _, err := os.Stat(videoPath); os.IsNotExist(err) {
		return "", errors.Errorf("视频文件不存在: %s", videoPath)
	}

	// 验证文件格式
	ext := strings.ToLower(filepath.Ext(videoPath))
	supportedFormats := []string{".mp4", ".mov", ".avi", ".mkv"}
	supported := false
	for _, format := range supportedFormats {
		if ext == format {
			supported = true
			break
		}
	}
	if !supported {
		return "", errors.Errorf("不支持的视频格式: %s，支持格式: %v", ext, supportedFormats)
	}

	return videoPath, nil
}

// publishImageContentInternal 执行图文内容发布
func (s *XiaohongshuService) publishImageContentInternal(ctx context.Context, content xiaohongshu.PublishImageContent) error {
	logrus.Info("创建浏览器实例用于发布")
	b := browser.NewBrowser(configs.IsHeadless())
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	logrus.Info("创建发布Action")
	action, err := xiaohongshu.NewPublishImageAction(page)
	if err != nil {
		logrus.Errorf("创建发布Action失败: %v", err)
		return err
	}

	logrus.Info("开始执行发布操作")
	// 执行发布
	err = action.Publish(ctx, content)
	if err != nil {
		logrus.Errorf("执行发布操作失败: %v", err)
		return err
	}

	logrus.Info("发布操作完成")
	return nil
}

// publishVideoContentInternal 执行视频内容发布
func (s *XiaohongshuService) publishVideoContentInternal(ctx context.Context, content xiaohongshu.PublishVideoContent) error {
	logrus.Info("创建浏览器实例用于视频发布")
	b := browser.NewBrowser(configs.IsHeadless())
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	logrus.Info("创建视频发布Action")
	action, err := xiaohongshu.NewPublishVideoAction(page)
	if err != nil {
		logrus.Errorf("创建视频发布Action失败: %v", err)
		return err
	}

	logrus.Info("开始执行视频发布操作")
	// 执行发布
	err = action.PublishVideo(ctx, content)
	if err != nil {
		logrus.Errorf("执行视频发布操作失败: %v", err)
		return err
	}

	logrus.Info("视频发布操作完成")
	return nil
}

// ListFeeds 获取Feeds列表
func (s *XiaohongshuService) ListFeeds(ctx context.Context) (*FeedsListResponse, error) {
	b := browser.NewBrowser(configs.IsHeadless())
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	// 创建 Feeds 列表 action
	action := xiaohongshu.NewFeedsListAction(page)

	// 获取 Feeds 列表
	feeds, err := action.GetFeedsList(ctx)
	if err != nil {
		return nil, err
	}

	response := &FeedsListResponse{
		Feeds: feeds,
		Count: len(feeds),
	}

	return response, nil
}

func (s *XiaohongshuService) SearchFeeds(ctx context.Context, keyword string) (*FeedsListResponse, error) {
	b := browser.NewBrowser(configs.IsHeadless())
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	action := xiaohongshu.NewSearchAction(page)

	feeds, err := action.Search(ctx, keyword)
	if err != nil {
		return nil, err
	}

	response := &FeedsListResponse{
		Feeds: feeds,
		Count: len(feeds),
	}

	return response, nil
}

// PerformLogin 执行登录流程
func (s *XiaohongshuService) PerformLogin(ctx context.Context) error {
	// 登录时不能使用无头模式，需要用户界面交互
	b := browser.NewBrowser(false)
	defer b.Close()

	page := b.NewPage()
	defer page.Close()

	loginAction := xiaohongshu.NewLogin(page)

	// 检查是否已登录
	isLoggedIn, err := loginAction.CheckLoginStatus(ctx)
	if err != nil {
		return errors.Wrap(err, "检查登录状态失败")
	}

	if isLoggedIn {
		return nil // 已经登录，无需重复登录
	}

	// 执行登录流程
	if err := loginAction.Login(ctx); err != nil {
		return errors.Wrap(err, "登录流程失败")
	}

	// 保存 cookies
	if err := s.saveCookies(page); err != nil {
		return errors.Wrap(err, "保存 cookies 失败")
	}

	return nil
}

// saveCookies 保存浏览器 cookies
func (s *XiaohongshuService) saveCookies(page *rod.Page) error {
	cks, err := page.Browser().GetCookies()
	if err != nil {
		return errors.Wrap(err, "获取 cookies 失败")
	}

	data, err := json.Marshal(cks)
	if err != nil {
		return errors.Wrap(err, "序列化 cookies 失败")
	}

	cookieLoader := cookies.NewLoadCookie(cookies.GetCookiesFilePath())
	return cookieLoader.SaveCookies(data)
}
