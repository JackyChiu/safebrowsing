// Copyright 2023 Google Inc. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package safebrowsing provides access to Google Safe Browsing APIs.
//
// This package currently provides the v4 API implementation.
// For v5 API support, use the v5 subpackage.
package safebrowsing

import v4 "github.com/google/safebrowsing/v4"

// Re-export v4 API for backwards compatibility
const (
	DefaultServerURL = v4.DefaultServerURL
)

type (
	Config           = v4.Config
	SafeBrowser      = v4.SafeBrowser
	Stats            = v4.Stats
	ThreatType       = v4.ThreatType
	PlatformType     = v4.PlatformType
	ThreatEntryType  = v4.ThreatEntryType
	ThreatDescriptor = v4.ThreatDescriptor
	URLThreat        = v4.URLThreat
)

var (
	DefaultThreatLists = v4.DefaultThreatLists

	// Threat types
	ThreatType_Malware                       = v4.ThreatType_Malware
	ThreatType_PotentiallyHarmfulApplication = v4.ThreatType_PotentiallyHarmfulApplication
	ThreatType_SocialEngineering             = v4.ThreatType_SocialEngineering
	ThreatType_UnwantedSoftware              = v4.ThreatType_UnwantedSoftware

	// Platform types
	PlatformType_AllPlatforms = v4.PlatformType_AllPlatforms
	PlatformType_Android      = v4.PlatformType_Android
	PlatformType_AnyPlatform  = v4.PlatformType_AnyPlatform
	PlatformType_Chrome       = v4.PlatformType_Chrome
	PlatformType_iOS          = v4.PlatformType_iOS
	PlatformType_Linux        = v4.PlatformType_Linux
	PlatformType_OSX          = v4.PlatformType_OSX
	PlatformType_Windows      = v4.PlatformType_Windows

	// Threat entry types
	ThreatEntryType_URL        = v4.ThreatEntryType_URL
	ThreatEntryType_Executable = v4.ThreatEntryType_Executable
)

func NewSafeBrowser(c Config) (*SafeBrowser, error) {
	return v4.NewSafeBrowser(c)
}
