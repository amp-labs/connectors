package zoom

import (
	"context"
	"errors"
	"net/http"

	"github.com/amp-labs/connectors/common"
	"github.com/amp-labs/connectors/common/readhelper"
	"github.com/amp-labs/connectors/common/urlbuilder"
	"github.com/amp-labs/connectors/internal/parallelfetch"
	"github.com/amp-labs/connectors/providers/zoom/internal/core"
)

func (c *Connector) readForUsers(
	ctx context.Context,
	params common.ReadParams,
) (*common.ReadResult, error) {
	userIds, err := c.listAllUsers(ctx)
	if err != nil {
		return nil, err
	}

	// Parallelized read across all users.
	tasks := make([]parallelfetch.BatchTask[string, common.ReadResult], len(userIds))
	for index, userId := range userIds {
		// Each task reads records for a specific user.
		url, err := c.GetReadUrlForUser(params.ObjectName, userId)
		if err != nil {
			return nil, err
		}

		url.WithQueryParam("page_size", readhelper.PageSizeWithDefaultStr(params, core.DefaultPageSize))
		addTimeFilterParams(params, url)

		tasks[index] = c.createReadUserTask(ctx, params, userId, url)
	}

	return executeReadTasksUsers(ctx, c.Base, tasks)
}

func (c *Connector) readNextPageForUsers(ctx context.Context,
	params common.ReadParams,
	aggregateToken readhelper.AggregateNextPage[string],
) (*common.ReadResult, error) {
	tasks := make([]parallelfetch.BatchTask[string, common.ReadResult], len(aggregateToken))
	for index, token := range aggregateToken {
		userId := token.Context
		nextPageToken := token.Value.String()

		url, err := urlbuilder.New(nextPageToken)
		if err != nil {
			return nil, err
		}

		tasks[index] = c.createReadUserTask(ctx, params, userId, url)
	}

	return executeReadTasksUsers(ctx, c.Base, tasks)
}

type usersListResponse struct {
	NextPageToken string `json:"next_page_token"`
	Users         []struct {
		Id string `json:"id"`
	} `json:"users"`
}

func (c *Connector) listAllUsers(ctx context.Context) ([]string, error) {
	url, err := c.GetReadURL(core.ObjectNameUser)
	if err != nil {
		return nil, err
	}

	url.WithQueryParam("page_size", core.DefaultPageSize)

	userIds := make([]string, 0)

	for {
		res, err := c.JSONHTTPClient().Get(ctx, url.String())
		if err != nil {
			return nil, err
		}

		usersResp, err := common.UnmarshalJSON[usersListResponse](res)
		if err != nil {
			return nil, err
		}

		for _, user := range usersResp.Users {
			userIds = append(userIds, user.Id)
		}

		if usersResp.NextPageToken == "" || len(userIds) == 0 {
			return userIds, nil // => Desired return with collected ids.
		}

		// Prepare next page URL by advancing the page token.
		url.WithQueryParam("next_page_token", usersResp.NextPageToken)
	}
}

func (c *Connector) createReadUserTask(ctx context.Context,
	params common.ReadParams,
	userId string,
	url *urlbuilder.URL,
) parallelfetch.BatchTask[string, common.ReadResult] {
	return parallelfetch.BatchTask[string, common.ReadResult]{
		ID: userId,
		Request: common.BatchRequest{
			Method: http.MethodGet,
			URL:    url.String(),
		},
		Decode: func(response *common.JSONHTTPResponse) (common.ReadResult, error) {
			result, err := c.parseRecords(ctx, url, response, params)
			if err != nil {
				// AggregateReadResults expects struct value not a pointer.
				return common.ReadResult{}, err
			}

			return *result, nil
		},
	}
}

func executeReadTasksUsers(ctx context.Context,
	base *core.Base,
	tasks []parallelfetch.BatchTask[string, common.ReadResult],
) (*common.ReadResult, error) {
	result, err := parallelfetch.ExecuteBatch(ctx, base.JSONHTTPClient(), tasks)
	if err != nil {
		return nil, err
	}

	if len(result.Errors) != 0 {
		return nil, errors.Join(result.Errors.Values()...)
	}

	return readhelper.AggregateReadResults(
		result.Records,
		func(userId string) string {
			// User ID uniquely identifies the source for next-page token resolution.
			// The context for this NextPageToken is represented solely by userId.
			return userId
		},
		func(userId string, row *common.ReadResultRow) {
			// Enhance fields to indicate what user this row is associated with.
			row.Fields[core.FieldUserId] = userId
		},
	)
}
