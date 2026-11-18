package anandfactory

import "context"

func (c *Client) Calibrate(ctx context.Context, providerID, programID, imagePath string, opts *CalibrateOptions) (*CalibrationResult, error) {
	extra := map[string]string{
		"provider_id": providerID,
		"program_id":  programID,
	}
	if opts != nil && opts.StationID != "" {
		extra["station_id"] = opts.StationID
	}
	data, err := c.uploadFile(ctx, "/services/calibrate", "file", imagePath, extra)
	if err != nil {
		return nil, err
	}
	return decode[CalibrationResult](data)
}

type CalibrateOptions struct {
	StationID string
}

