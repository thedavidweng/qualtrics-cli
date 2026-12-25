package qualtrics

import (
	"context"
)

type Survey struct {
	SurveyID     string `json:"SurveyID"`
	SurveyName   string `json:"SurveyName"`
	OwnerID      string `json:"OwnerID"`
	BrandID      string `json:"BrandID"`
	DivisionID   string `json:"DivisionID"`
	SurveyStatus string `json:"SurveyStatus"`
	CreationDate string `json:"CreationDate"`
	LastModified string `json:"LastModified"`
	LastAccessed string `json:"LastAccessed"`
}

type SurveyList struct {
	Elements []Survey `json:"elements"`
}

func (c *Client) ListSurveys(ctx context.Context, opts ListOptions) (Page[Survey], error) {
	return listPage[Survey](ctx, c, pathWithQuery("/surveys", opts), opts)
}

func (c *Client) GetSurvey(ctx context.Context, surveyID string) (Survey, error) {
	var out Survey
	if err := c.get(ctx, "/surveys/"+surveyID, &out); err != nil {
		return Survey{}, err
	}
	return out, nil
}

type CreateSurveyRequest struct {
	SurveyName      string `json:"SurveyName"`
	Language        string `json:"Language"`
	ProjectCategory string `json:"ProjectCategory"`
}

func (c *Client) CreateSurvey(ctx context.Context, req CreateSurveyRequest) (Survey, error) {
	var out Survey
	if err := c.post(ctx, "/survey-definitions", req, &out); err != nil {
		return Survey{}, err
	}
	return out, nil
}

func (c *Client) DeleteSurvey(ctx context.Context, surveyID string) error {
	return c.delete(ctx, "/survey-definitions/"+surveyID)
}
