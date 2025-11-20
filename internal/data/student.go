package data

import (
	"student/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
)

// StudentPO 持久化对象 (Persistence Object) 和表是一一对应的
type StudentPO struct {
	ID        int32          `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name      string         `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Age       int32          `gorm:"column:age;type:int;not null" json:"age"`
	Sex       string         `gorm:"column:sex;type:varchar(50);not null" json:"sex"`
	Email     string         `gorm:"column:email;type:varchar(100);not null;uniqueIndex" json:"email"`
	Phone     string         `gorm:"column:phone;type:varchar(20)" json:"phone"`
	Address   string         `gorm:"column:address;type:varchar(200)" json:"address"`
	Class     string         `gorm:"column:class;type:varchar(50);not null" json:"class"`
	StudentID string         `gorm:"column:student_id;type:varchar(20);not null;uniqueIndex" json:"studentId"`
	Status    int32          `gorm:"column:status;type:tinyint;default:1" json:"status"` // 1-正常 2-休学 3-毕业
	CreatedAt int32          `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt int32          `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"deletedAt"`
}

// TableName 指定表名
func (StudentPO) TableName() string {
	return "students"
}

// studentRepo 仓储实现
type studentRepo struct {
	data *Data
}

// 创建仓储实例
func NewStudentRepo(data *Data) biz.StudentRepo {
	return &studentRepo{
		data: data,
	}
}

// GetStudent 根据ID获取学生信息
func (s *studentRepo) GetStudent(id int32) (*biz.Student, error) {
	var stu StudentPO
	result := s.data.db.Where("id = ?", id).First(&stu)
	if result.Error != nil {
		return nil, result.Error
	}
	return POTODO(&stu), nil
}

// GetStudentByStudentID 根据学号获取学生信息
func (s *studentRepo) GetStudentByStudentID(studentID string) (*biz.Student, error) {
	var stu StudentPO
	result := s.data.db.Where("student_id = ?", studentID).First(&stu)
	if result.Error != nil {
		return nil, result.Error
	}
	return POTODO(&stu), nil
}

// GetStudentByEmail 根据邮箱获取学生信息
func (s *studentRepo) GetStudentByEmail(email string) (*biz.Student, error) {
	var stu StudentPO
	result := s.data.db.Where("email = ?", email).First(&stu)
	if result.Error != nil {
		return nil, result.Error
	}
	return POTODO(&stu), nil
}

// CreateStudent 创建学生
func (s *studentRepo) CreateStudent(stu *biz.Student) (int32, error) {
	stupo := DOTOPO(stu)
	result := s.data.db.Create(stupo)
	if result.Error != nil {
		return 0, result.Error
	}
	return stupo.ID, nil
}

// UpdateStudent 更新学生信息
func (s *studentRepo) UpdateStudent(stu *biz.Student) (*biz.Student, error) {

	log.Info("data/student.go-UpdateStudent开始")
	// 构建更新字段的 map，只包含非零值
	updateData := make(map[string]interface{})

	if stu.Name != "" {
		updateData["name"] = stu.Name
	}
	if stu.Age > 0 {
		updateData["age"] = stu.Age
	}
	if stu.Sex != "" {
		updateData["sex"] = stu.Sex
	}
	if stu.Email != "" {
		updateData["email"] = stu.Email
	}
	if stu.Phone != "" {
		updateData["phone"] = stu.Phone
	}
	if stu.Address != "" {
		updateData["address"] = stu.Address
	}
	if stu.Class != "" {
		updateData["class"] = stu.Class
	}
	if stu.StudentId != "" {
		updateData["student_id"] = stu.StudentId
	}
	if stu.Status > 0 {
		updateData["status"] = stu.Status
	}

	// 直接更新，不先查询
	if err := s.data.db.Model(&StudentPO{}).Where("id = ?", stu.Id).Updates(updateData).Error; err != nil {
		return nil, err
	}

	// 查询更新后的数据返回
	var updatedStu StudentPO
	if err := s.data.db.Where("id = ?", stu.Id).First(&updatedStu).Error; err != nil {
		return nil, err
	}

	return POTODO(&updatedStu), nil
}

// DeleteStudent 删除学生（软删除）
func (s *studentRepo) DeleteStudent(id int32) (int32, error) {
	result := s.data.db.Where("id = ?", id).Delete(&StudentPO{})
	if result.Error != nil {
		return 0, result.Error
	}
	return id, nil
}

// ListStudents 获取学生列表
func (s *studentRepo) ListStudents(page, pageSize int32, filters map[string]interface{}) ([]*biz.Student, int64, error) {
	var students []StudentPO
	var total int64

	db := s.data.db.Model(&StudentPO{})

	// 应用过滤条件
	if class, ok := filters["class"]; ok {
		db = db.Where("class = ?", class)
	}
	if status, ok := filters["status"]; ok {
		db = db.Where("status = ?", status)
	}
	if name, ok := filters["name"]; ok {
		db = db.Where("name LIKE ?", "%"+name.(string)+"%")
	}

	// 获取总数
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	result := db.Offset(int(offset)).Limit(int(pageSize)).Find(&students)
	if result.Error != nil {
		return nil, 0, result.Error
	}

	// 转换为 DO
	var studentDOs []*biz.Student
	for _, po := range students {
		studentDOs = append(studentDOs, POTODO(&po))
	}

	return studentDOs, total, nil
}

// BatchCreateStudents 批量创建学生
func (s *studentRepo) BatchCreateStudents(students []*biz.Student) ([]int32, error) {
	var pos []*StudentPO
	var ids []int32

	for _, stu := range students {
		pos = append(pos, DOTOPO(stu))
	}

	result := s.data.db.Create(&pos)
	if result.Error != nil {
		return nil, result.Error
	}

	for _, po := range pos {
		ids = append(ids, po.ID)
	}

	return ids, nil
}

// UpdateStudentStatus 更新学生状态
func (s *studentRepo) UpdateStudentStatus(id int32, status int32) error {
	result := s.data.db.Model(&StudentPO{}).Where("id = ?", id).Update("status", status)
	return result.Error
}

// POToDO 将持久化对象转换为领域对象
func POTODO(po *StudentPO) *biz.Student {
	return &biz.Student{
		Id:        po.ID,
		Name:      po.Name,
		Age:       po.Age,
		Sex:       po.Sex,
		Email:     po.Email,
		Phone:     po.Phone,
		Address:   po.Address,
		Class:     po.Class,
		StudentId: po.StudentID,
		Status:    po.Status,
		CreatedAt: po.CreatedAt,
		UpdatedAt: po.UpdatedAt,
	}
}

// DOToPO 将领域对象转换为持久化对象
func DOTOPO(do *biz.Student) *StudentPO {
	return &StudentPO{
		ID:        do.Id,
		Name:      do.Name,
		Age:       do.Age,
		Sex:       do.Sex,
		Email:     do.Email,
		Phone:     do.Phone,
		Address:   do.Address,
		Class:     do.Class,
		StudentID: do.StudentId,
		Status:    do.Status,
	}
}
