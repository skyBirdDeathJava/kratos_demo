package service

import (
	"context"
	"strings"
	"student/internal/biz"

	pb "student/api/student/v1"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/emptypb"
)

type StudentService struct {
	pb.UnimplementedStudentServer
	stuUseCase *biz.StudentUseCase
}

func NewStudentService(stuUseCase *biz.StudentUseCase) *StudentService {
	return &StudentService{
		stuUseCase: stuUseCase,
	}
}

func (s *StudentService) GetStudent(ctx context.Context, req *pb.GetStudentRequest) (*pb.GetStudentResponse, error) {
	id := req.GetId()
	if id <= 0 {
		return nil, pb.ErrorUserNotFound("user %d not found", id)
	}

	stu, err := s.stuUseCase.GetStudent(ctx, id)
	if err != nil {
		return nil, err
	}

	return &pb.GetStudentResponse{
		Student: s.toStudentInfo(stu),
	}, nil
}

func (s *StudentService) GetStudentByStudentID(ctx context.Context, req *pb.GetStudentByStudentIDRequest) (*pb.GetStudentResponse, error) {
	studentID := req.GetStudentId()
	if studentID == "" {
		return nil, errors.BadRequest("INVALID_PARAMETER", "studentID cannot be empty")

	}

	stu, err := s.stuUseCase.GetStudentByStudentID(ctx, studentID)
	if err != nil {
		return nil, err
	}

	return &pb.GetStudentResponse{
		Student: s.toStudentInfo(stu),
	}, nil
}

func (s *StudentService) GetStudentByEmail(ctx context.Context, req *pb.GetStudentByEmailRequest) (*pb.GetStudentResponse, error) {
	email := req.GetEmail()
	if email == "" {
		return nil, errors.BadRequest("INVALID_PARAMETER", "email cannot be empty")

	}

	stu, err := s.stuUseCase.GetStudentByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	return &pb.GetStudentResponse{
		Student: s.toStudentInfo(stu),
	}, nil
}

func (s *StudentService) CreateStudent(ctx context.Context, req *pb.CreateStudentRequest) (*pb.CreateStudentResponse, error) {
	stu, err := s.stuUseCase.CreateStudent(ctx, &biz.Student{
		Name:      req.GetName(),
		Age:       req.GetAge(),
		Sex:       req.GetSex(),
		Email:     req.GetEmail(),
		Phone:     req.GetPhone(),
		Address:   req.GetAddress(),
		Class:     req.GetClass(),
		StudentId: req.GetStudentId(),
		Status:    req.GetStatus(),
	})

	if err != nil {
		return nil, err
	}

	return &pb.CreateStudentResponse{
		Id: stu.Id,
	}, nil
}

func (s *StudentService) UpdateStudent(ctx context.Context, req *pb.UpdateStudentRequest) (*pb.UpdateStudentResponse, error) {

	log.Info("=== service/student.go-UpdateStudent Start ===")
	log.Infof("UpdateStudent called with: id=%d, name='%s', age=%d, phone='%s'",
		req.GetId(), req.GetName(), req.GetAge(), req.GetPhone())

	// 参数校验
	if req.GetId() <= 0 {
		return nil, errors.BadRequest("INVALID_PARAMETER", "id must be greater than 0")
	}

	// 构建更新对象
	updateStudent := &biz.Student{
		Id: req.GetId(),
	}

	hasUpdate := false

	// 检查每个字段是否有值（非零值）
	if req.GetName() != "" {
		updateStudent.Name = req.GetName()
		hasUpdate = true
	}

	if req.GetAge() != 0 {
		if req.GetAge() <= 0 || req.GetAge() > 150 {
			return nil, errors.BadRequest("INVALID_PARAMETER", "age must be between 1 and 150")
		}
		updateStudent.Age = req.GetAge()
		hasUpdate = true
	}

	if req.GetSex() != "" {
		if req.GetSex() != "男" && req.GetSex() != "女" {
			return nil, errors.BadRequest("INVALID_PARAMETER", "sex must be '男' or '女'")
		}
		updateStudent.Sex = req.GetSex()
		hasUpdate = true
	}

	if req.GetEmail() != "" {
		if !strings.Contains(req.GetEmail(), "@") {
			return nil, errors.BadRequest("INVALID_PARAMETER", "invalid email format")
		}
		updateStudent.Email = req.GetEmail()
		hasUpdate = true
	}

	// Phone 特殊处理：空字符串表示要清空该字段
	if req.GetPhone() != "" {
		if len(req.GetPhone()) != 11 {
			return nil, errors.BadRequest("INVALID_PARAMETER", "phone number must be 11 digits")
		}
		updateStudent.Phone = req.GetPhone()
		hasUpdate = true
	} else if req.GetPhone() == "" {
		// 明确传递空字符串表示要清空手机号
		updateStudent.Phone = ""
		hasUpdate = true
	}

	if req.GetAddress() != "" {
		updateStudent.Address = req.GetAddress()
		hasUpdate = true
	}

	if req.GetClass() != "" {
		updateStudent.Class = req.GetClass()
		hasUpdate = true
	}

	if req.GetStudentId() != "" {
		updateStudent.StudentId = req.GetStudentId()
		hasUpdate = true
	}

	if req.GetStatus() != 0 {
		if req.GetStatus() < 1 || req.GetStatus() > 3 {
			return nil, errors.BadRequest("INVALID_PARAMETER", "status must be between 1 and 3")
		}
		updateStudent.Status = req.GetStatus()
		hasUpdate = true
	}

	// 检查是否至少更新了一个字段
	if !hasUpdate {
		return nil, errors.BadRequest("INVALID_PARAMETER", "at least one field must be provided for update")
	}

	stu, err := s.stuUseCase.UpdateStudent(ctx, updateStudent)
	if err != nil {
		return nil, err
	}

	return &pb.UpdateStudentResponse{
		Student: s.toStudentInfo(stu),
	}, nil
}

func (s *StudentService) DeleteStudent(ctx context.Context, req *pb.DeleteStudentRequest) (*pb.DeleteStudentResponse, error) {
	id, err := s.stuUseCase.DeleteStudent(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &pb.DeleteStudentResponse{
		Id: id,
	}, nil
}

func (s *StudentService) ListStudents(ctx context.Context, req *pb.ListStudentsRequest) (*pb.ListStudentsResponse, error) {
	filters := make(map[string]interface{})
	if req.GetClass() != "" {
		filters["class"] = req.GetClass()
	}
	if req.GetStatus() != 0 {
		filters["status"] = req.GetStatus()
	}
	if req.GetName() != "" {
		filters["name"] = req.GetName()
	}

	students, total, err := s.stuUseCase.ListStudents(ctx, req.GetPage(), req.GetPageSize(), filters)
	if err != nil {
		return nil, err
	}

	var studentInfos []*pb.StudentInfo
	for _, stu := range students {
		studentInfos = append(studentInfos, s.toStudentInfo(stu))
	}

	return &pb.ListStudentsResponse{
		Students: studentInfos,
		Total:    total,
		Page:     req.GetPage(),
		PageSize: req.GetPageSize(),
	}, nil
}

func (s *StudentService) UpdateStudentStatus(ctx context.Context, req *pb.UpdateStudentStatusRequest) (*emptypb.Empty, error) {
	err := s.stuUseCase.UpdateStudentStatus(ctx, req.GetId(), req.GetStatus())
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *StudentService) BatchCreateStudents(ctx context.Context, req *pb.BatchCreateStudentsRequest) (*pb.BatchCreateStudentsResponse, error) {
	var students []*biz.Student
	for _, stuReq := range req.GetStudents() {
		students = append(students, &biz.Student{
			Name:      stuReq.GetName(),
			Age:       stuReq.GetAge(),
			Sex:       stuReq.GetSex(),
			Email:     stuReq.GetEmail(),
			Phone:     stuReq.GetPhone(),
			Address:   stuReq.GetAddress(),
			Class:     stuReq.GetClass(),
			StudentId: stuReq.GetStudentId(),
			Status:    stuReq.GetStatus(),
		})
	}

	ids, err := s.stuUseCase.BatchCreateStudents(ctx, students)
	if err != nil {
		return nil, err
	}

	return &pb.BatchCreateStudentsResponse{
		Ids: ids,
	}, nil
}

// toStudentInfo 将 biz.Student 转换为 pb.StudentInfo
func (s *StudentService) toStudentInfo(stu *biz.Student) *pb.StudentInfo {
	if stu == nil {
		return nil
	}
	return &pb.StudentInfo{
		Id:        stu.Id,
		Name:      stu.Name,
		Age:       stu.Age,
		Sex:       stu.Sex,
		Email:     stu.Email,
		Phone:     stu.Phone,
		Address:   stu.Address,
		Class:     stu.Class,
		StudentId: stu.StudentId,
		Status:    stu.Status,
		CreatedAt: stu.CreatedAt,
		UpdatedAt: stu.UpdatedAt,
	}
}
