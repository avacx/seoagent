package xiaohongshu

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/pkg/errors"
)

// PublishImageContent 发布图文内容
type PublishImageContent struct {
	Title      string
	Content    string
	ImagePaths []string
}

// PublishVideoContent 发布视频内容
type PublishVideoContent struct {
	Title     string
	Content   string
	VideoPath string
	CoverPath string
}

type PublishAction struct {
	page *rod.Page
}

const (
	urlOfPublic = `https://creator.xiaohongshu.com/publish/publish?source=official`
)

func NewPublishImageAction(page *rod.Page) (*PublishAction, error) {

	pp := page.Timeout(60 * time.Second)

	pp.MustNavigate(urlOfPublic)

	pp.MustElement(`div.upload-content`).MustWaitVisible()
	slog.Info("wait for upload-content visible success")

	// 等待一段时间确保页面完全加载
	time.Sleep(1 * time.Second)

	createElems := pp.MustElements("div.creator-tab")
	slog.Info("foundcreator-tab elements", "count", len(createElems))
	for _, elem := range createElems {
		text, err := elem.Text()
		if err != nil {
			slog.Error("获取元素文本失败", "error", err)
			continue
		}

		if text == "上传图文" {
			if err := elem.Click(proto.InputMouseButtonLeft, 1); err != nil {
				slog.Error("点击元素失败", "error", err)
				continue
			}
			break
		}
	}

	time.Sleep(1 * time.Second)

	return &PublishAction{
		page: pp,
	}, nil
}

func NewPublishVideoAction(page *rod.Page) (*PublishAction, error) {

	pp := page.Timeout(120 * time.Second)

	pp.MustNavigate(urlOfPublic)

	pp.MustElement(`div.upload-content`).MustWaitVisible()
	slog.Info("wait for upload-content visible success")

	// 等待一段时间确保页面完全加载
	time.Sleep(1 * time.Second)

	createElems := pp.MustElements("div.creator-tab")
	slog.Info("foundcreator-tab elements", "count", len(createElems))
	for _, elem := range createElems {
		text, err := elem.Text()
		if err != nil {
			slog.Error("获取元素文本失败", "error", err)
			continue
		}

		if text == "上传视频" {
			if err := elem.Click(proto.InputMouseButtonLeft, 1); err != nil {
				slog.Error("点击元素失败", "error", err)
				continue
			}
			break
		}
	}

	time.Sleep(2 * time.Second)

	return &PublishAction{
		page: pp,
	}, nil
}

func (p *PublishAction) Publish(ctx context.Context, content PublishImageContent) error {
	if len(content.ImagePaths) == 0 {
		return errors.New("图片不能为空")
	}

	page := p.page.Context(ctx)

	if err := uploadImages(page, content.ImagePaths); err != nil {
		return errors.Wrap(err, "小红书上传图片失败")
	}

	if err := submitPublish(page, content.Title, content.Content); err != nil {
		return errors.Wrap(err, "小红书发布失败")
	}

	return nil
}

func (p *PublishAction) PublishVideo(ctx context.Context, content PublishVideoContent) error {
	if content.VideoPath == "" {
		return errors.New("视频路径不能为空")
	}

	slog.Info("开始发布视频", "video_path", content.VideoPath, "cover_path", content.CoverPath)
	page := p.page.Context(ctx)

	if err := uploadVideo(page, content.VideoPath, content.CoverPath); err != nil {
		slog.Error("上传视频失败", "error", err)
		return errors.Wrap(err, "小红书上传视频失败")
	}

	slog.Info("视频上传完成，开始提交发布")
	if err := submitPublish(page, content.Title, content.Content); err != nil {
		slog.Error("提交发布失败", "error", err)
		return errors.Wrap(err, "小红书发布失败")
	}

	slog.Info("视频发布流程完成")
	return nil
}

func uploadImages(page *rod.Page, imagesPaths []string) error {
	pp := page.Timeout(30 * time.Second)

	// 等待上传输入框出现
	uploadInput := pp.MustElement(".upload-input")

	// 上传多个文件
	uploadInput.MustSetFiles(imagesPaths...)

	// 等待上传完成
	time.Sleep(3 * time.Second)

	return nil
}

func uploadVideo(page *rod.Page, videoPath string, coverPath string) error {
	slog.Info("开始上传视频", "video_path", videoPath, "cover_path", coverPath)
	pp := page.Timeout(300 * time.Second) // 视频上传需要更长时间

	// 等待视频上传输入框出现
	slog.Info("查找视频上传输入框")
	uploadInput := pp.MustElement(".upload-input")
	slog.Info("找到视频上传输入框")

	// 上传视频文件
	slog.Info("开始上传视频文件")
	uploadInput.MustSetFiles(videoPath)
	slog.Info("视频文件已上传，等待处理")

	// 等待视频上传和处理完成，通过多种方式检查
	slog.Info("等待视频上传和处理完成")
	uploadComplete := false
	maxWaitTime := 120 * time.Second
	checkInterval := 2 * time.Second

	for elapsed := time.Duration(0); elapsed < maxWaitTime; elapsed += checkInterval {
		time.Sleep(checkInterval)

		// 方法1: 检查是否有视频预览
		if videoPreview, err := pp.Element("video"); err == nil {
			slog.Info("找到视频预览元素")
			uploadComplete = true
			break
		}

		// 方法2: 检查是否有上传进度完成的标识
		if progressElem, err := pp.Element(".upload-progress.completed, .progress-100, [class*='upload-success']"); err == nil {
			slog.Info("发现上传进度完成标识")
			uploadComplete = true
			break
		}

		// 方法3: 检查发布按钮是否可用（通常视频处理完成后发布按钮会变为可用）
		if submitBtn, err := pp.Element("div.submit div.d-button-content:not(.disabled):not([disabled])"); err == nil {
			if class, _ := submitBtn.Attribute("class"); class != nil && !strings.Contains(*class, "disabled") {
				slog.Info("发布按钮已可用，视频处理可能完成")
				uploadComplete = true
				break
			}
		}

		slog.Info("视频仍在处理中", "elapsed", elapsed)
	}

	if !uploadComplete {
		slog.Error("视频上传或处理超时")
		return errors.New("视频上传或处理超时")
	}
	slog.Info("视频上传和处理完成")

	// 如果提供了封面图，上传封面
	if coverPath != "" {
		slog.Info("开始上传视频封面")
		// 查找封面上传区域，可能需要等待视频处理完成后出现
		time.Sleep(5 * time.Second)

		// 尝试查找封面上传输入框
		coverInputs, err := pp.Elements(".cover-upload input[type='file']")
		if err == nil && len(coverInputs) > 0 {
			slog.Info("找到封面上传输入框，开始上传封面")
			coverInputs[0].MustSetFiles(coverPath)
			time.Sleep(2 * time.Second)
			slog.Info("封面上传完成")
		} else {
			slog.Warn("未找到封面上传输入框，跳过封面上传")
		}
	}

	slog.Info("视频上传流程完成")
	return nil
}

func submitPublish(page *rod.Page, title, content string) error {
	slog.Info("开始填写标题", "title", title)
	titleElem := page.MustElement("div.d-input input")
	titleElem.MustInput(title)

	time.Sleep(1 * time.Second)

	slog.Info("开始填写内容", "content", content)
	if contentElem, ok := getContentElement(page); ok {
		contentElem.MustInput(content)
	} else {
		slog.Error("没有找到内容输入框")
		return errors.New("没有找到内容输入框")
	}

	time.Sleep(1 * time.Second)

	slog.Info("查找并点击发布按钮")
	submitButton := page.MustElement("div.submit div.d-button-content")
	submitButton.MustClick()
	slog.Info("已点击发布按钮")

	// 等待发布完成确认
	slog.Info("等待发布完成确认")
	err := page.Timeout(60 * time.Second).Race().
		ElementFunc(func(p *rod.Page) (*rod.Element, error) {
			// 查找成功提示
			return p.Element(".success, .toast-success, [class*='success'], .notify-success")
		}).MustHandle(func(e *rod.Element) {
		slog.Info("发现成功提示元素")
	}).
		ElementFunc(func(p *rod.Page) (*rod.Element, error) {
			// 查找发布完成后的跳转页面或确认
			return p.Element(".publish-result, .result-page, [class*='result']")
		}).MustHandle(func(e *rod.Element) {
		slog.Info("发现发布结果页面")
	}).
		ElementFunc(func(p *rod.Page) (*rod.Element, error) {
			// 查找错误提示
			return p.Element(".error, .toast-error, [class*='error'], .notify-error")
		}).MustHandle(func(e *rod.Element) {
		text, _ := e.Text()
		slog.Error("发现错误提示", "error_text", text)
	}).
		ElementFunc(func(p *rod.Page) (*rod.Element, error) {
			// 检查URL是否变化，发布成功后通常会跳转
			if strings.Contains(p.MustInfo().URL, "publish") {
				return nil, errors.New("still on publish page")
			}
			slog.Info("页面已跳转，可能发布成功")
			return p.Element("body"), nil
		}).MustHandle(func(e *rod.Element) {
		slog.Info("页面跳转确认发布成功")
	}).
		Do()

	if err != nil {
		slog.Error("等待发布确认超时", "error", err)
		return errors.New("发布可能失败：未收到确认信息")
	}

	time.Sleep(3 * time.Second)
	slog.Info("发布提交完成")
	return nil
}

// 查找内容输入框 - 使用Race方法处理两种样式
func getContentElement(page *rod.Page) (*rod.Element, bool) {
	var foundElement *rod.Element
	var found bool

	page.Race().
		Element("div.ql-editor").MustHandle(func(e *rod.Element) {
		foundElement = e
		found = true
	}).
		ElementFunc(func(page *rod.Page) (*rod.Element, error) {
			return findTextboxByPlaceholder(page)
		}).MustHandle(func(e *rod.Element) {
		foundElement = e
		found = true
	}).
		MustDo()

	if found {
		return foundElement, true
	}

	slog.Warn("no content element found by any method")
	return nil, false
}

func findTextboxByPlaceholder(page *rod.Page) (*rod.Element, error) {
	elements := page.MustElements("p")
	if elements == nil {
		return nil, errors.New("no p elements found")
	}

	// 查找包含指定placeholder的元素
	placeholderElem := findPlaceholderElement(elements, "输入正文描述")
	if placeholderElem == nil {
		return nil, errors.New("no placeholder element found")
	}

	// 向上查找textbox父元素
	textboxElem := findTextboxParent(placeholderElem)
	if textboxElem == nil {
		return nil, errors.New("no textbox parent found")
	}

	return textboxElem, nil
}

func findPlaceholderElement(elements []*rod.Element, searchText string) *rod.Element {
	for _, elem := range elements {
		placeholder, err := elem.Attribute("data-placeholder")
		if err != nil || placeholder == nil {
			continue
		}

		if strings.Contains(*placeholder, searchText) {
			return elem
		}
	}
	return nil
}

func findTextboxParent(elem *rod.Element) *rod.Element {
	currentElem := elem
	for i := 0; i < 5; i++ {
		parent, err := currentElem.Parent()
		if err != nil {
			break
		}

		role, err := parent.Attribute("role")
		if err != nil || role == nil {
			currentElem = parent
			continue
		}

		if *role == "textbox" {
			return parent
		}

		currentElem = parent
	}
	return nil
}
