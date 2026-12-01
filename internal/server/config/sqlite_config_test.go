//
//  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.
//

package config

import (
	"testing"

	"github.com/spf13/viper"
)

func TestSQLiteMetadataHasNoHost(t *testing.T) {
	t.Setenv("DB_TYPE", "sqlite")
	cfg := &Config{}
	if err := cfg.GetEnvironments(); err != nil {
		t.Fatal(err)
	}
	if got := cfg.DatabaseType(); got != "sqlite" {
		t.Fatalf("database type = %q, want sqlite", got)
	}

	t.Setenv("DB_TYPE", "")
	file := &Config{}
	v := viper.New()
	v.Set("general", map[string]interface{}{"database": "sqlite"})
	v.Set("mysql", map[string]interface{}{"host": "mysql", "name": "dolphin_platform_rag"})
	if err := file.ParseGeneralConfig(v); err != nil {
		t.Fatal(err)
	}
	if err := file.ParseDatabaseConfig(v); err != nil {
		t.Fatal(err)
	}
	if got := file.DatabaseType(); got != "sqlite" {
		t.Fatalf("file database type = %q, want sqlite", got)
	}
	if got := file.GetMySQLConfig().Host; got != "" {
		t.Fatalf("sqlite metadata parsed a mysql host %q", got)
	}
}
