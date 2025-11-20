package service

import (
	"context"
	"student/internal/biz"

	pb "student/api/student/v1"
)

type StudentService struct {
	pb.UnimplementedStudentServer
	stuUserCase *biz.StudentUseCase
}

func NewStudentService(stuUserCase *biz.StudentUseCase) *StudentService {

	return &StudentService{
		stuUserCase: stuUserCase,
	}
}

func (s *StudentService) GetStudent(ctx context.Context, req *pb.GetStudentRequest) (*pb.GetStudentResponse, error) {

	id := req.GetId()
	if id <= 0 {
		return &pb.GetStudentResponse{}, pb.ErrorUserNotFound("user %d not found", id)
	}

	//业务逻辑
	stu, error := s.stuUserCase.GetStudent(ctx, id)
	if error != nil {
		return &pb.GetStudentResponse{}, error
	}

	return &pb.GetStudentResponse{
		Id:   stu.Id,
		Name: stu.Name,
		Sex:  stu.Sex,
		Age:  stu.Age,
	}, nil
}
func (s *StudentService) CreateStudent(ctx context.Context, req *pb.CreateStudentRequest) (*pb.CreateStudentResponse, error) {

	stu, error := s.stuUserCase.CreateStudent(ctx, &biz.Student{

		Name: req.GetName(),
		Sex:  req.GetSex(),
		Age:  req.GetAge(),
	})

	if error != nil {
		return &pb.CreateStudentResponse{}, error
	}

	return &pb.CreateStudentResponse{
		Id: stu.Id,
	}, nil
}
func (s *StudentService) UpdateStudent(ctx context.Context, req *pb.UpdateStudentRequest) (*pb.UpdateStudentResponse, error) {

	stu, error := s.stuUserCase.UpdateStudent(ctx, &biz.Student{
		Id:   req.GetId(),
		Name: req.GetName(),
		Sex:  req.GetSex(),
		Age:  req.GetAge(),
	})

	if error != nil {
		return &pb.UpdateStudentResponse{}, error
	}
	return &pb.UpdateStudentResponse{
		Id: stu.Id,
	}, nil
}
func (s *StudentService) DeleteStudent(ctx context.Context, req *pb.DeleteStudentRequest) (*pb.DeleteStudentResponse, error) {

	id, err := s.stuUserCase.DeleteStudent(ctx, req.GetId())
	if err != nil {
		return &pb.DeleteStudentResponse{}, err
	}
	return &pb.DeleteStudentResponse{
		Id: id,
	}, nil
}
