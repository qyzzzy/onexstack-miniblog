// Copyright 2025 qinyun <qinyun_77@163.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/qyzzzy/onexstack/miniblog. The professional
// version of this repository is https://github.com/qyzzzy/onexstack-miniblog.git.

package model

import (
	"github.com/onexstack/miniblog/internal/pkg/rid"
	"gorm.io/gorm"
)

func (m *PostM) AfterCreate(tx *gorm.DB) error {
	m.PostID = rid.PostID.New(uint64(m.ID))

	return tx.Save(m).Error
}

// AfterCreate 在创建数据库记录之后生成 userID.
func (m *UserM) AfterCreate(tx *gorm.DB) error {
	m.UserID = rid.UserID.New(uint64(m.ID))

	return tx.Save(m).Error
}
