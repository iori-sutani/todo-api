// handler/todo.goと同じ発想。DB接続をここでもっておいて、リゾルバで使いまわす。
package graph

import "gorm.io/gorm"

type Resolver struct {
	DB *gorm.DB
}
