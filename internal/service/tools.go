package service

import (
	"context"
	"fmt"

	"github.com/imroc/req/v3"
)

const (
	// 每日诗词接口，来源：https://github.com/vv314/quotes
	defaultJinrishiciURL = "https://v2.jinrishici.com/sentence"
	// 每日一句接口，来源：https://github.com/vv314/quotes
	defaultShanbayURL = "https://apiv3.shanbay.com/weapps/dailyquote/quote"

	// 今日诗词用户 Token，永久有效。
	jinrishiciToken = "UytpzP3ncj3C2aJ6bwXpqr1rq3IKmjK4"
)

type ToolsService interface {
	JinrishiciSentence(ctx context.Context) (*JinrishiciSentence, error)
	ShanbayQuote(ctx context.Context) (*ShanbayQuote, error)
}

type toolsService struct {
	client        *req.Client
	jinrishiciURL string
	shanbayURL    string
}

func NewToolsService(client *req.Client) ToolsService {
	return &toolsService{
		client:        client,
		jinrishiciURL: defaultJinrishiciURL,
		shanbayURL:    defaultShanbayURL,
	}
}

func (s *toolsService) JinrishiciSentence(ctx context.Context) (*JinrishiciSentence, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetHeader("X-User-Token", jinrishiciToken).
		Get(s.jinrishiciURL)
	if err != nil {
		return nil, fmt.Errorf("jinrishici sentence: %w", err)
	}

	var result jinrishiciAPIResponse
	if err := resp.UnmarshalJson(&result); err != nil {
		if !resp.IsSuccessState() {
			return nil, fmt.Errorf("jinrishici sentence: unexpected status %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("jinrishici sentence: %w", err)
	}
	if result.Status != "success" {
		return nil, fmt.Errorf("jinrishici sentence: %s (%d)", result.ErrMessage, result.ErrCode)
	}
	return result.Data, nil
}

func (s *toolsService) ShanbayQuote(ctx context.Context) (*ShanbayQuote, error) {
	resp, err := s.client.R().SetContext(ctx).Get(s.shanbayURL)
	if err != nil {
		return nil, fmt.Errorf("shanbay quote: %w", err)
	}
	if !resp.IsSuccessState() {
		return nil, fmt.Errorf("shanbay quote: unexpected status %d", resp.StatusCode)
	}

	var quote ShanbayQuote
	if err := resp.UnmarshalJson(&quote); err != nil {
		return nil, fmt.Errorf("shanbay quote: %w", err)
	}
	return &quote, nil
}
