mockgen -destination=mocks/user/mock_db_interface.go -package=mocks Look_your_pet/pkg/app/user/storage DBinterface
mockgen -destination=mocks/user/mock_row_interface.go -package=mocks Look_your_pet/pkg/app/user/storage RowInterface
mockgen -destination=mocks/user/mock_service_interface.go -package=mocks Look_your_pet/pkg/app/user/port UserServiceInterface
mockgen -destination=mocks/user/mock_storage_interface.go -package=mocks Look_your_pet/pkg/app/user/port UserStorageInterface
mockgen -destination=mocks/publication/mock_db_interface.go -package=mocks Look_your_pet/pkg/app/publication/storage DBinterface
mockgen -destination=mocks/publication/mock_service_interface.go -package=mocks Look_your_pet/pkg/app/publication/port PublicationServiceInterface
mockgen -destination=mocks/publication/mock_storage_interface.go -package=mocks Look_your_pet/pkg/app/publication/port PublicationStorageInterface