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

package dao

import (
	"context"
	"strings"
	"testing"

	"ragflow/internal/entity"
)

func TestProcessSQLiteDoesNotOpenMySQLOrCreateUsers(t *testing.T) {
	previous := DB
	t.Cleanup(func() { DB = previous })

	if err := initProcessSQLite(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if DB == nil || DB.Dialector.Name() != "sqlite" {
		t.Fatalf("dialector = %v, want sqlite", DB)
	}
	if strings.Contains(processSQLiteDSN, "mysql") {
		t.Fatalf("process store DSN names mysql: %s", processSQLiteDSN)
	}
	var users int64
	if err := DB.Model(&entity.User{}).Count(&users).Error; err != nil {
		t.Fatal(err)
	}
	if users != 0 {
		t.Fatalf("metadata users = %d, want 0", users)
	}
}
