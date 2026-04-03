package handlers

import (
	"finance-dashboard/internal/api/middleware"
	"finance-dashboard/internal/models"
	"finance-dashboard/internal/services"
	"finance-dashboard/internal/utils"
	apperrors "finance-dashboard/internal/utils/errors"
	"finance-dashboard/internal/utils/validator"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidRequestBody, err))
		return
	}

	if err := validator.Validate(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.FieldValidationFailed, err))
		return
	}

	authData := middleware.GetAuthData(c)
	user, appErr := h.userService.CreateUser(c.Request.Context(), &req, authData.UserID)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.Created(c, "User created successfully", user.ToUserResponse())
}

func (h *UserHandler) GetUser(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "User ID is required"))
		return
	}

	user, appErr := h.userService.GetUserByID(c.Request.Context(), userID)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "User retrieved successfully", user.ToUserResponse())
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	var req models.FetchUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidQueryParam, err))
		return
	}

	pagination := utils.GetPaginationParams(c)
	req.Page = pagination.Page
	req.PerPage = pagination.PerPage

	users, total, appErr := h.userService.GetUsers(c.Request.Context(), req.ToInternal())
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	var responses []*models.UserResponse
	for _, user := range users {
		responses = append(responses, user.ToUserResponse())
	}

	meta := utils.PaginationMetaData(pagination.Page, pagination.PerPage, total)
	utils.OKWithMeta(c, "Users retrieved successfully", responses, meta)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "User ID is required"))
		return
	}

	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidRequestBody, err))
		return
	}

	if err := validator.Validate(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.FieldValidationFailed, err))
		return
	}

	authData := middleware.GetAuthData(c)
	updateUser := &models.UpdateUser{
		UserID:    userID,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		UpdatedBy: authData.UserID,
	}

	user, appErr := h.userService.UpdateUser(c.Request.Context(), updateUser)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "User updated successfully", user.ToUserResponse())
}

func (h *UserHandler) UpdateUserStatus(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "User ID is required"))
		return
	}

	var req models.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidRequestBody, err))
		return
	}

	if err := validator.Validate(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.FieldValidationFailed, err))
		return
	}

	authData := middleware.GetAuthData(c)
	user, appErr := h.userService.UpdateUserStatus(c.Request.Context(), userID, req.Status, authData.UserID)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "User status updated successfully", user.ToUserResponse())
}

func (h *UserHandler) UpdateUserRole(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "User ID is required"))
		return
	}

	var req models.UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidRequestBody, err))
		return
	}

	if err := validator.Validate(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.FieldValidationFailed, err))
		return
	}

	authData := middleware.GetAuthData(c)
	user, appErr := h.userService.UpdateUserRole(c.Request.Context(), userID, req.Role, authData.UserID)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "User role updated successfully", user.ToUserResponse())
}
