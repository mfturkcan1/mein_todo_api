package api

import (
	database "mein_todo_api/database/models"
	"mein_todo_api/internal/api/api_error"
	"mein_todo_api/internal/configuration"
	"mein_todo_api/internal/util"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

type TokenDto struct {
	CompanyId   *pgtype.UUID      `json:"company_id"`
	UserId      pgtype.UUID       `json:"user_id"`
	UserType    database.UserRole `json:"user_type"`
	PhoneNumber string            `json:"phone_number"`
	Email       string            `json:"email"`
	FirstName   string            `json:"first_name"`
	LastName    string            `json:"last_name"`
}

func (t *TokenDto) GetFullName() string {
	return t.FirstName + " " + t.LastName
}

type Service struct {
	config *configuration.AppConfig
	secret string
}

func NewTokenUtil(config *configuration.AppConfig) *Service {
	return &Service{
		config: config,
		secret: config.SecretKey,
	}
}

type JwtCustomClaims struct {
	TokenDto TokenDto
	jwt.RegisteredClaims
}

func (service *Service) GetSecret() []byte {
	return []byte(service.secret)
}

func (*Service) GetUserFromContext(c *echo.Context) (*TokenDto, error) {
	if c == nil {
		return nil, echo.ErrInternalServerError
	}

	if user, ok := (*c).Get("user").(*jwt.Token); ok {
		if claims, okClaims := user.Claims.(jwt.MapClaims); okClaims {
			dtoMap, casted := claims["TokenDto"].(map[string]interface{})

			if dtoMap == nil || !casted {
				return nil, api_error.ErrInvalidToken
			}

			tokenDto, err := util.MapToStruct[TokenDto](dtoMap)

			if err != nil {
				return nil, api_error.ErrInvalidToken
			}
			return tokenDto, nil
		}
	}

	return nil, api_error.ErrInvalidToken
}

func GetStringFieldFromContext(c *echo.Context, fieldName string) (*string, error) {
	if c == nil {
		return nil, echo.ErrInternalServerError
	}

	if user, ok := (*c).Get("user").(*jwt.Token); ok {
		if claims, okClaims := user.Claims.(jwt.MapClaims); okClaims {
			tokenDtoMap, ok := claims["TokenDto"].(map[string]interface{})

			if !ok {
				return nil, api_error.ErrInvalidToken
			}

			field, casted := tokenDtoMap[fieldName].(string)

			if !casted || field == "" {
				return nil, api_error.ErrInvalidToken
			}

			return &field, nil
		}
	}

	return nil, api_error.ErrInvalidToken
}

func GetFloatFieldFromContext(c *echo.Context, fieldName string) (*float64, error) {
	if c == nil {
		return nil, echo.ErrInternalServerError
	}

	if user, ok := (*c).Get("user").(*jwt.Token); ok {
		if claims, okClaims := user.Claims.(jwt.MapClaims); okClaims {
			tokenDtoMap, ok := claims["TokenDto"].(map[string]interface{})

			if !ok {
				return nil, api_error.ErrInvalidToken
			}

			field, casted := tokenDtoMap[fieldName].(float64)

			if !casted {
				return nil, api_error.ErrInvalidToken
			}

			return &field, nil
		}
	}

	return nil, api_error.ErrInvalidToken
}

func (*Service) CheckUserContext(c *echo.Context) error {
	if c == nil {
		return echo.ErrInternalServerError
	}
	if user, ok := (*c).Get("user").(*jwt.Token); ok {
		if claims, okClaims := user.Claims.(jwt.MapClaims); okClaims {
			_, ok := claims["TokenDto"].(map[string]interface{})
			if !ok {
				return api_error.ErrInvalidToken
			}
			return nil
		}
	}

	return api_error.ErrInvalidToken
}

func GetUserTypeFromContext(c *echo.Context) (*database.UserRole, error) {
	userTypeFloat, err := GetStringFieldFromContext(c, "user_type")

	if err != nil || userTypeFloat == nil {
		return nil, err
	}

	userTypeInt := *userTypeFloat

	return new(database.UserRole(userTypeInt)), nil
}

func CheckAdminFromContext(c *echo.Context) (bool, error) {
	userType, err := GetUserTypeFromContext(c)

	if err != nil || userType == nil {
		return false, err
	}

	return *userType == database.UserRoleADMIN, nil

}

func (service *Service) GetPhoneNumberFromContext(c *echo.Context) (*string, error) {
	return GetStringFieldFromContext(c, "phone_number")
}

func (service *Service) GetEmailFromContext(c *echo.Context) (*string, error) {
	return GetStringFieldFromContext(c, "email")
}

func (service *Service) GetUserIdFromContext(c *echo.Context) (*string, error) {
	return GetStringFieldFromContext(c, "user_id")
}

func (service *Service) GetCompanyIdFromContext(c *echo.Context) (*string, error) {
	return GetStringFieldFromContext(c, "company_id")
}

func (*Service) GetUserCompanyIdFromContext(c *echo.Context) (*string, *string, error) {
	if c == nil {
		return nil, nil, echo.ErrInternalServerError
	}

	if user, ok := (*c).Get("user").(*jwt.Token); ok {
		if claims, okClaims := user.Claims.(jwt.MapClaims); okClaims {
			userId, castedUserId := claims["user_id"].(*string)
			companyId, castedCompanyId := claims["company_id"].(*string)

			if !castedUserId || !castedCompanyId || userId == nil || companyId == nil {
				return nil, nil, api_error.ErrInvalidToken
			}

			return userId, companyId, nil
		}
	}

	return nil, nil, api_error.ErrInvalidToken
}

func (service *Service) CreateJwtToken(tokenDto TokenDto) (string, float64, error) {
	tt := time.Hour * 24 * 7

	claims := &JwtCustomClaims{
		tokenDto,
		jwt.RegisteredClaims{
			Subject:   tokenDto.UserId.String(),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tt)),
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	token, err := t.SignedString(service.GetSecret())

	return token, tt.Seconds(), err
}
