package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// respondError 返回错误响应
func respondError(c *gin.Context, statusCode int, code, message string, details any) {
	response := ErrorResponse{
		Error:   message,
		Code:    code,
		Details: details,
	}

	logrus.Errorf("%s %s %s %d", c.Request.Method, c.Request.URL.Path,
		c.GetString("account"), statusCode)

	c.JSON(statusCode, response)
}

// respondSuccess 返回成功响应
func respondSuccess(c *gin.Context, data any, message string) {
	response := SuccessResponse{
		Success: true,
		Data:    data,
		Message: message,
	}

	logrus.Infof("%s %s %s %d", c.Request.Method, c.Request.URL.Path,
		c.GetString("account"), http.StatusOK)

	c.JSON(http.StatusOK, response)
}

// checkLoginStatusHandler 检查登录状态
func (s *AppServer) checkLoginStatusHandler(c *gin.Context) {
	status, err := s.xiaohongshuService.CheckLoginStatus(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "STATUS_CHECK_FAILED",
			"检查登录状态失败", err.Error())
		return
	}

	c.Set("account", "ai-report")
	respondSuccess(c, status, "检查登录状态成功")
}

// loginHandler 执行登录流程
func (s *AppServer) loginHandler(c *gin.Context) {
	// 设置更长的超时时间用于登录流程（10分钟）
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Minute)
	defer cancel()

	// 执行登录流程
	err := s.xiaohongshuService.PerformLogin(ctx)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "LOGIN_FAILED",
			"登录失败", err.Error())
		return
	}

	// 登录成功后检查状态
	status, err := s.xiaohongshuService.CheckLoginStatus(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "STATUS_CHECK_FAILED",
			"登录后检查状态失败", err.Error())
		return
	}

	c.Set("account", "ai-report")
	respondSuccess(c, status, "登录成功")
}

// publishHandler 发布内容
func (s *AppServer) publishHandler(c *gin.Context) {
	logrus.Info("开始处理发布请求")

	// 解析 multipart form 数据
	if err := c.Request.ParseMultipartForm(32 << 20); err != nil { // 32 MB
		logrus.Errorf("解析 multipart form 失败: %v", err)
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST",
			"解析表单数据失败", err.Error())
		return
	}

	// 获取基本参数
	title := c.PostForm("title")
	content := c.PostForm("content")
	contentType := c.PostForm("type")

	logrus.Infof("发布请求参数: 标题=%s, 类型=%s", title, contentType)

	if title == "" || content == "" || contentType == "" {
		logrus.Error("缺少必需参数")
		respondError(c, http.StatusBadRequest, "MISSING_PARAMS",
			"缺少必需参数", "title, content, type 参数都是必需的")
		return
	}

	var req PublishRequest
	req.Title = title
	req.Content = content
	req.Type = contentType

	// 根据类型处理文件
	switch contentType {
	case "image":
		// 处理图片文件
		form, _ := c.MultipartForm()
		files := form.File["images"]
		logrus.Infof("收到图片文件数量: %d", len(files))

		for _, file := range files {
			// 保存文件到临时目录
			tempPath := filepath.Join(os.TempDir(), file.Filename)
			if err := c.SaveUploadedFile(file, tempPath); err != nil {
				logrus.Errorf("保存图片文件失败: %v", err)
				respondError(c, http.StatusInternalServerError, "SAVE_FILE_FAILED",
					"保存文件失败", err.Error())
				return
			}
			req.Images = append(req.Images, tempPath)
			logrus.Infof("保存图片文件: %s -> %s", file.Filename, tempPath)
		}

	case "video":
		// 处理视频文件
		file, err := c.FormFile("video")
		if err != nil {
			logrus.Errorf("获取视频文件失败: %v", err)
			respondError(c, http.StatusBadRequest, "NO_VIDEO_FILE",
				"未找到视频文件", err.Error())
			return
		}

		// 保存视频文件到临时目录
		tempPath := filepath.Join(os.TempDir(), file.Filename)
		if err := c.SaveUploadedFile(file, tempPath); err != nil {
			logrus.Errorf("保存视频文件失败: %v", err)
			respondError(c, http.StatusInternalServerError, "SAVE_FILE_FAILED",
				"保存文件失败", err.Error())
			return
		}
		req.Video = tempPath
		logrus.Infof("保存视频文件: %s -> %s", file.Filename, tempPath)

		// 处理封面文件（可选）
		if coverFile, err := c.FormFile("cover"); err == nil {
			coverPath := filepath.Join(os.TempDir(), coverFile.Filename)
			if err := c.SaveUploadedFile(coverFile, coverPath); err == nil {
				req.Cover = coverPath
				logrus.Infof("保存封面文件: %s -> %s", coverFile.Filename, coverPath)
			}
		}
	}

	// 执行发布
	result, err := s.xiaohongshuService.PublishContent(c.Request.Context(), &req)
	if err != nil {
		logrus.Errorf("发布内容失败: %v", err)
		respondError(c, http.StatusInternalServerError, "PUBLISH_FAILED",
			"发布失败", err.Error())
		return
	}

	logrus.Infof("发布内容成功: %+v", result)
	respondSuccess(c, result, "发布成功")
}

// listFeedsHandler 获取Feeds列表
func (s *AppServer) listFeedsHandler(c *gin.Context) {
	// 获取 Feeds 列表
	result, err := s.xiaohongshuService.ListFeeds(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "LIST_FEEDS_FAILED",
			"获取Feeds列表失败", err.Error())
		return
	}

	c.Set("account", "ai-report")
	respondSuccess(c, result, "获取Feeds列表成功")
}

// searchFeedsHandler 搜索Feeds
func (s *AppServer) searchFeedsHandler(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		respondError(c, http.StatusBadRequest, "MISSING_KEYWORD",
			"缺少关键词参数", "keyword parameter is required")
		return
	}

	// 搜索 Feeds
	result, err := s.xiaohongshuService.SearchFeeds(c.Request.Context(), keyword)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "SEARCH_FEEDS_FAILED",
			"搜索Feeds失败", err.Error())
		return
	}

	c.Set("account", "ai-report")
	respondSuccess(c, result, "搜索Feeds成功")
}

// healthHandler 健康检查
func healthHandler(c *gin.Context) {
	respondSuccess(c, map[string]any{
		"status":    "healthy",
		"service":   "xiaohongshu-mcp",
		"account":   "ai-report",
		"timestamp": "now",
	}, "服务正常")
}
