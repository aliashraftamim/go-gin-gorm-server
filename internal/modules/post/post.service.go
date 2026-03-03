package post

import (
	"go-gin-server/internal/models"
)

type PostService struct {
	repo *PostRepo
}

func NewPostService(repo *PostRepo) *PostService {
	return &PostService{repo: repo}
}

func (s *PostService) CreatePost(dto CreatePostDto) (*models.Post, error) {

	post := &models.Post{
		Title:    dto.Title,
		PostBody: dto.PostBody,
	}

	err := s.repo.Create(post)

	if err != nil {
		return nil, err
	}

	return post, nil
}
