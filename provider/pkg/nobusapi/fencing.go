package nobusapi

import (
	"context"
	"errors"
	"net/http"
)

var ErrFenceUnobservable = errors.New("instance restart lock is not independently observable")

// FenceAction is fixed to the two documented operations required for retiring
// an old cluster incarnation. It never deletes the instance or its boot volume.
func (c *Client) FenceAction(ctx context.Context, req BaseServerRequest, lock bool) error {
	if req.ServerID == "" || req.ProjectID == "" || req.AvailabilityZone == "" {
		return ErrInvalid
	}
	path := "/api/v3/instance/shutdown"
	if lock {
		path = "/api/v3/instance/lock-instance"
	}
	var response struct {
		Status bool `json:"status"`
	}
	if err := c.do(ctx, http.MethodPost, path, nil, req, &response); err != nil {
		return err
	}
	if !response.Status {
		return errors.New("Nobus refused the instance fencing action")
	}
	return nil
}

func (c *Client) ObserveFence(ctx context.Context, project, az, id string) (*Instance, error) {
	if project == "" || az == "" || id == "" {
		return nil, ErrInvalid
	}
	query := projectQuery(project, az)
	query.Set("server_id", id)
	var response struct {
		Status bool     `json:"status"`
		Data   Instance `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v3/instance", query, nil, &response); err != nil {
		if !errors.Is(err, ErrNotFound) {
			return nil, err
		}
		query.Del("server_id")
		query.Set("id", id)
		query.Set("limit", "1")
		var listed struct {
			Status bool       `json:"status"`
			Data   []Instance `json:"data"`
		}
		if err = c.do(ctx, http.MethodGet, "/api/v3/instance/list", query, nil, &listed); err != nil {
			return nil, err
		}
		if !listed.Status || listed.Data == nil || len(listed.Data) != 0 {
			return nil, ErrFenceUnobservable
		}
		return &Instance{ID: id, Status: "DELETED", Deleted: true}, nil
	}
	if !response.Status || response.Data.ID != id || response.Data.Locked == nil {
		return nil, ErrFenceUnobservable
	}
	return &response.Data, nil
}
