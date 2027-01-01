//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package config_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-oapi-tools/config"
)

func TestLoadGenerateConfig(t *testing.T) {
	config, err := config.LoadGenerateConfig("testdata/generate.conf")
	require.NoError(t, err)
	require.NotNil(t, config)
}
