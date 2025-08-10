package api

import (
	"fmt"

	resty "github.com/go-resty/resty/v2"
)

const (
	regionEndpointPath = "/api/dcim/regions/"
)

type NetboxService struct {
	Client    *resty.Client
	AuthToken string
}

func (s *NetboxService) CreateRegion(request CreateRegionRequest) (response CreateRegionResponse, err error) {
	requester := s.Client.R()
	authToken := s.AuthToken
	resp, err := requester.
		SetHeader("Content-Type", "application/json").
		SetHeader("Authorization", fmt.Sprintf("Token %s", authToken)).
		SetBody(request).SetResult(&response).Post(regionEndpointPath)
	if err != nil {
		return response, err
	}

	if resp.IsError() {
		return response, fmt.Errorf("Status: %v.\n Error Message: %v", resp.StatusCode(), resp.Error())
	}

	return response, nil
}

func (s *NetboxService) DeleteRegion(request []DeleteRegionUnit) (err error) {
	requester := s.Client.R()
	authToken := s.AuthToken
	resp, err := requester.
		SetHeader("Content-Type", "application/json").
		SetHeader("Authorization", fmt.Sprintf("Token %s", authToken)).
		SetBody(request).Delete(regionEndpointPath)
	if err != nil {
		return err
	}

	if resp.IsError() {
		return fmt.Errorf("Status: %v.\n Error Message: %v", resp.StatusCode(), resp.Error())
	}

	return nil
}
