package cache

import (
	"context"
	"fmt"
	"time"
)

type Student struct {
	Id        int32  `json:"id"`
	Name      string `json:"name"`
	Sex       string `json:"sex"`
	Age       int32  `json:"age"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Address   string `json:"address"`
	Class     string `json:"class"`
	StudentId string `json:"studentId"`
	Status    int32  `json:"status"`
	CreatedAt int32  `json:"createdAt"`
	UpdatedAt int32  `json:"updatedAt"`
}

// StudentCache 学生缓存专用操作
type StudentCache struct {
	client *Client //redisClient
}

func NewStudentCache(client *Client) *StudentCache {
	return &StudentCache{
		client: client,
	}
}

// GetStudent 获取学生缓存
func (s *StudentCache) GetStudent(ctx context.Context, id int32) (*Student, error) {
	key := s.getStudentKey(id)
	var student Student
	err := s.client.GetObject(ctx, key, &student)
	if err != nil {
		return nil, err
	}
	return &student, nil
}

// SetStudent 设置学生缓存
func (s *StudentCache) SetStudent(ctx context.Context, id int32, student interface{}, expire time.Duration) error {
	key := s.getStudentKey(id)
	return s.client.SetObject(ctx, key, student, expire)
}

// DeleteStudent 删除学生缓存
func (s *StudentCache) DeleteStudent(ctx context.Context, id int32) error {
	key := s.getStudentKey(id)
	return s.client.Del(ctx, key)
}

func (s *StudentCache) getStudentKey(id int32) string {
	return fmt.Sprintf("student:%d", id)
}
