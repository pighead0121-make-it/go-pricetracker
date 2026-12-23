package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const linePushEndpoint = "https://api.line.me/v2/bot/message/push"

type PriceNotifier interface {
	NotifyPriceDrop(ctx context.Context, owner string, p *Product, oldPrice int) error
}

type LineNotifier struct {
	client        *http.Client
	channelToken  string
	ownerToUserID map[string]string
}

func NewLineNotifier(client *http.Client, channelToken string, ownerToUserID map[string]string) *LineNotifier {
	return &LineNotifier{
		client:        client,
		channelToken:  channelToken,
		ownerToUserID: ownerToUserID,
	}
}

func (n *LineNotifier) NotifyPriceDrop(ctx context.Context, owner string, p *Product, oldPrice int) error {
	userID, ok := n.ownerToUserID[owner]
	if !ok || userID == "" {
		return fmt.Errorf("no line user id mapped for owner: %s", owner)
	}

	text := fmt.Sprintf(
		"📉 降價通知！\n%s\n原價：NT$ %d → 現價：NT$ %d\n%s",
		p.Name, oldPrice, p.CurrentPrice, p.TargetURL,
	)

	payload := struct {
		To       string `json:"to"`
		Messages []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"messages"`
	}{
		To: userID,
		Messages: []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}{
			{Type: "text", Text: text},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal line payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, linePushEndpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("new line request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+n.channelToken)

	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("send line push: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("line api status %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}
