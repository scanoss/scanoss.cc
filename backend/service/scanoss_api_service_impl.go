// SPDX-License-Identifier: MIT
/*
 * Copyright (C) 2025 SCANOSS.COM
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 */

package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
	scanossapi "github.com/scanoss/scanoss.api-sdk"
	"github.com/scanoss/scanoss.cc/backend/entities"
	"github.com/scanoss/scanoss.cc/internal/config"
	"github.com/scanoss/scanoss.cc/internal/scanossclient"
	"github.com/scanoss/scanoss.cc/internal/utils"
	"github.com/scanoss/scanoss.go/pkg/scanoss"
)

const apiRequestTimeout = 30 * time.Second

var errAPIKeyNotConfigured = errors.New("SCANOSS API key not configured")

type ScanossApiServiceImpl struct {
	ctx context.Context
}

func NewScanossApiServiceImpl() ScanossApiService {
	return &ScanossApiServiceImpl{ctx: context.Background()}
}

func (s *ScanossApiServiceImpl) SetContext(ctx context.Context) {
	s.ctx = ctx
}

// client is built per call so a key or URL changed in the settings dialog applies immediately.
func (s *ScanossApiServiceImpl) client() (*scanoss.Client, error) {
	if err := scanossclient.ValidateAPIURL(config.GetInstance().GetApiUrl()); err != nil {
		return nil, err
	}
	if config.GetInstance().GetApiToken() == "" {
		return nil, errAPIKeyNotConfigured
	}
	return scanossclient.New(scanoss.Config{Timeout: apiRequestTimeout})
}

func (s *ScanossApiServiceImpl) SearchComponents(request entities.ComponentSearchRequest) (entities.ComponentSearchResponse, error) {
	if err := utils.GetValidator().Struct(request); err != nil {
		return entities.ComponentSearchResponse{}, fmt.Errorf("invalid search request: %w", err)
	}
	client, err := s.client()
	if err != nil {
		return entities.ComponentSearchResponse{}, err
	}
	res, err := client.Components.Search(s.ctx, scanoss.ComponentSearch{
		Search:    request.Search,
		Vendor:    request.Vendor,
		Component: request.Component,
		PurlType:  request.Package,
		Limit:     int(request.Limit),
		Offset:    int(request.Offset),
	})
	if err != nil {
		log.Error().Err(err).Msg("SCANOSS component search failed")
		return entities.ComponentSearchResponse{}, fmt.Errorf("API call failed: %w", err)
	}
	return toComponentSearchResponse(res), nil
}

func (s *ScanossApiServiceImpl) GetLicensesByPurl(request entities.ComponentRequest) (entities.GetLicensesByPurlResponse, error) {
	if err := utils.GetValidator().Struct(request); err != nil {
		return entities.GetLicensesByPurlResponse{}, fmt.Errorf("invalid get license request: %w", err)
	}
	client, err := s.client()
	if err != nil {
		return entities.GetLicensesByPurlResponse{}, err
	}
	res, err := client.Licenses.Component(s.ctx, scanoss.Component{Purl: request.Purl, Requirement: request.Requirement})
	if err != nil {
		log.Error().Err(err).Str("purl", request.Purl).Msg("SCANOSS license lookup failed")
		return entities.GetLicensesByPurlResponse{}, fmt.Errorf("API call failed: %w", err)
	}
	return toLicensesByPurlResponse(res), nil
}

func toComponentSearchResponse(res *scanossapi.ComponentsSearchResponse) entities.ComponentSearchResponse {
	out := entities.ComponentSearchResponse{Components: []entities.SearchedComponent{}}
	if res == nil {
		return out
	}
	out.Status = entities.StatusResponse{Status: string(res.Status.Status), Message: res.Status.Message}
	for _, hit := range res.Components {
		out.Components = append(out.Components, entities.SearchedComponent{
			Component: deref(hit.Name),
			Purl:      deref(hit.Purl),
			URL:       deref(hit.Url),
		})
	}
	return out
}

func toLicensesByPurlResponse(res *scanossapi.ComponentLicenseResponse) entities.GetLicensesByPurlResponse {
	var out entities.GetLicensesByPurlResponse
	if res == nil {
		return out
	}
	if res.Status != nil {
		out.Status = entities.StatusResponse{Message: deref(res.Status.Message)}
		if res.Status.Status != nil {
			out.Status.Status = string(*res.Status.Status)
		}
	}
	if c := res.Component; c != nil {
		out.Component = entities.ComponentLicenseInfo{
			Purl:      deref(c.Purl),
			Version:   deref(c.Version),
			Statement: deref(c.Statement),
		}
		if c.Licenses != nil {
			for _, l := range *c.Licenses {
				out.Component.Licenses = append(out.Component.Licenses, entities.LicenseInfo{Id: deref(l.Id), FullName: deref(l.FullName)})
			}
		}
	}
	return out
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}
