package biz

import (
	"context"
	"student/internal/cache"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
)

// Student 领域对象定义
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

// StudentRepo 仓储接口（依赖倒置）
type StudentRepo interface {
	GetStudent(id int32) (*Student, error)
	GetStudentByStudentID(studentID string) (*Student, error)
	GetStudentByEmail(email string) (*Student, error)
	CreateStudent(student *Student) (int32, error)
	UpdateStudent(student *Student) (*Student, error)
	DeleteStudent(id int32) (int32, error)
	ListStudents(page, pageSize int32, filters map[string]interface{}) ([]*Student, int64, error)
	UpdateStudentStatus(id int32, status int32) error
	BatchCreateStudents(students []*Student) ([]int32, error)
}

// StudentUseCase 用例层
type StudentUseCase struct {
	repo     StudentRepo
	stuCache *cache.StudentCache
	log      *log.Helper
}

func NewStudentUseCase(repo StudentRepo, stuCache *cache.StudentCache, logger log.Logger) *StudentUseCase {
	return &StudentUseCase{
		repo:     repo,
		stuCache: stuCache,
		log:      log.NewHelper(log.With(logger, "module", "student/usecase")),
	}
}

// GetStudent 获取学生信息
func (s *StudentUseCase) GetStudent(ctx context.Context, id int32) (*Student, error) {
	// 先查缓存，再查数据库
	if stu, err := s.stuCache.GetStudent(ctx, id); err == nil && stu != nil {

		log.Infof("缓存命中,查询到学生信息")
		return (*Student)(stu), nil
	}

	// 缓存没有命中，查询数据库
	stu, err := s.repo.GetStudent(id)
	if err != nil {
		return nil, err
	}

	// 数据库有，写入缓存
	s.stuCache.SetStudent(ctx, id, stu, 5*time.Minute)

	return stu, nil
}

// GetStudentByStudentID 根据学号获取学生信息
func (s *StudentUseCase) GetStudentByStudentID(ctx context.Context, studentID string) (*Student, error) {
	stu, err := s.repo.GetStudentByStudentID(studentID)
	if err != nil {
		return nil, err
	}

	// 同时写入缓存
	s.stuCache.SetStudent(ctx, stu.Id, stu, 5*time.Minute)
	return stu, nil
}

// GetStudentByEmail 根据邮箱获取学生信息
func (s *StudentUseCase) GetStudentByEmail(ctx context.Context, email string) (*Student, error) {
	stu, err := s.repo.GetStudentByEmail(email)
	if err != nil {
		return nil, err
	}

	// 同时写入缓存
	s.stuCache.SetStudent(ctx, stu.Id, stu, 5*time.Minute)
	return stu, nil
}

// CreateStudent 创建学生
func (s *StudentUseCase) CreateStudent(ctx context.Context, student *Student) (*Student, error) {
	// 参数校验
	if err := s.validateStudent(student); err != nil {
		return nil, err
	}

	// 检查学号是否已存在
	if _, err := s.repo.GetStudentByStudentID(student.StudentId); err == nil {
		return nil, errors.New(400, "DuplicateStudentID", "学号已存在")
	}

	// 检查邮箱是否已存在
	if _, err := s.repo.GetStudentByEmail(student.Email); err == nil {
		return nil, errors.New(400, "DuplicateEmail", "邮箱已存在")
	}

	id, err := s.repo.CreateStudent(student)
	if err != nil {
		return nil, err
	}

	// 创建记录，写入缓存
	student.Id = id
	log.Infof("创建学生记录写入缓存")
	s.stuCache.SetStudent(ctx, id, student, 5*time.Minute)

	return student, nil
}

// UpdateStudent 更新学生信息
func (s *StudentUseCase) UpdateStudent(ctx context.Context, student *Student) (*Student, error) {

	log.Info("biz/student.go-UpdateStudent开始")
	// 参数校验
	if student.Id <= 0 {
		return nil, errors.New(400, "InvalidId", "ID不能为空")
	}

	// 检查学号是否被其他学生使用
	if existing, err := s.repo.GetStudentByStudentID(student.StudentId); err == nil && existing.Id != student.Id {
		return nil, errors.New(400, "DuplicateStudentID", "学号已被其他学生使用")
	}

	// 检查邮箱是否被其他学生使用
	if existing, err := s.repo.GetStudentByEmail(student.Email); err == nil && existing.Id != student.Id {
		return nil, errors.New(400, "DuplicateEmail", "邮箱已被其他学生使用")
	}

	stu, err := s.repo.UpdateStudent(student)
	if err != nil {
		return nil, err
	}

	// 更新数据库，删除缓存
	log.Infof("更新学生记录失效缓存")
	s.stuCache.DeleteStudent(ctx, stu.Id)

	return stu, nil
}

// DeleteStudent 删除学生
func (s *StudentUseCase) DeleteStudent(ctx context.Context, id int32) (int32, error) {
	if id <= 0 {
		return 0, errors.New(400, "InvalidId", "ID不能为空")
	}

	stuId, err := s.repo.DeleteStudent(id)
	if err != nil {
		return 0, err
	}

	// 删除缓存
	log.Infof("删除学生记录失效缓存")
	s.stuCache.DeleteStudent(ctx, stuId)

	return stuId, nil
}

// ListStudents 获取学生列表
func (s *StudentUseCase) ListStudents(ctx context.Context, page, pageSize int32, filters map[string]interface{}) ([]*Student, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	return s.repo.ListStudents(page, pageSize, filters)
}

// UpdateStudentStatus 更新学生状态
func (s *StudentUseCase) UpdateStudentStatus(ctx context.Context, id int32, status int32) error {
	if id <= 0 {
		return errors.New(400, "InvalidId", "ID不能为空")
	}
	if status < 1 || status > 3 {
		return errors.New(400, "InvalidStatus", "状态值无效")
	}

	err := s.repo.UpdateStudentStatus(id, status)
	if err != nil {
		return err
	}

	// 更新状态后删除缓存
	log.Infof("更新学生状态失效缓存")
	s.stuCache.DeleteStudent(ctx, id)
	return nil
}

// BatchCreateStudents 批量创建学生
func (s *StudentUseCase) BatchCreateStudents(ctx context.Context, students []*Student) ([]int32, error) {
	if len(students) == 0 {
		return nil, errors.New(400, "EmptyStudents", "学生列表不能为空")
	}
	if len(students) > 100 {
		return nil, errors.New(400, "TooManyStudents", "一次最多创建100个学生")
	}

	// 校验所有学生信息
	for _, student := range students {
		if err := s.validateStudent(student); err != nil {
			return nil, err
		}
	}

	return s.repo.BatchCreateStudents(students)
}

// validateStudent 学生信息校验
func (s *StudentUseCase) validateStudent(student *Student) error {
	if student.Age < 0 || student.Age > 150 {
		return errors.New(400, "InvalidAge", "年龄必须在0-150之间")
	}

	if student.Name == "" {
		return errors.New(400, "InvalidName", "姓名不能为空")
	}

	if student.Sex == "" {
		return errors.New(400, "InvalidSex", "性别不能为空")
	}

	if student.Email == "" {
		return errors.New(400, "InvalidEmail", "邮箱不能为空")
	}

	if student.Class == "" {
		return errors.New(400, "InvalidClass", "班级不能为空")
	}

	if student.StudentId == "" {
		return errors.New(400, "InvalidStudentID", "学号不能为空")
	}

	if student.Status < 1 || student.Status > 3 {
		return errors.New(400, "InvalidStatus", "状态值无效")
	}

	return nil
}

// GetStudentStatusText 获取状态常量
func (s *StudentUseCase) GetStudentStatusText(status int32) string {
	switch status {
	case 1:
		return "正常"
	case 2:
		return "休学"
	case 3:
		return "毕业"
	default:
		return "未知"
	}
}
