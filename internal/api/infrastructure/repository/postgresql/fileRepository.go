package postgresql

import (
	"github.com/daeroworld/shared/database"
	sharedModel "github.com/daeroworld/shared/model"
)

type FileRepository struct {
	postgresql *database.PostgresqlWrapper
}

func NewFileRepository(postgresql *database.PostgresqlWrapper) *FileRepository {
	return &FileRepository{
		postgresql: postgresql,
	}
}

func (repo *FileRepository) FindByFilename(filename string) (*sharedModel.File, error) {
	var File sharedModel.File
	err := repo.postgresql.Driver.
		Where("filename = ?", filename).
		First(&File).Error

	if err != nil {
		return nil, err
	}

	return &File, nil
}
