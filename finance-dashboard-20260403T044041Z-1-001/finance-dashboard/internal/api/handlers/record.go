package handlers

import (
	"finance-dashboard/internal/api/middleware"
	"finance-dashboard/internal/models"
	"finance-dashboard/internal/services"
	"finance-dashboard/internal/utils"
	"finance-dashboard/internal/utils/constants"
	apperrors "finance-dashboard/internal/utils/errors"
	"finance-dashboard/internal/utils/validator"
	"time"

	"github.com/gin-gonic/gin"
)

type RecordHandler struct {
	recordService *services.RecordService
}

func NewRecordHandler(recordService *services.RecordService) *RecordHandler {
	return &RecordHandler{recordService: recordService}
}

func (h *RecordHandler) CreateRecord(c *gin.Context) {
	var req models.CreateRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidRequestBody, err))
		return
	}

	if err := validator.Validate(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.FieldValidationFailed, err))
		return
	}

	authData := middleware.GetAuthData(c)
	record, appErr := h.recordService.CreateRecord(c.Request.Context(), &req, authData.UserID)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.Created(c, "Record created successfully", record.ToRecordResponse())
}

func (h *RecordHandler) GetRecord(c *gin.Context) {
	recordID := c.Param("id")
	if recordID == "" {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "Record ID is required"))
		return
	}

	record, appErr := h.recordService.GetRecordByID(c.Request.Context(), recordID)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "Record retrieved successfully", record.ToRecordResponse())
}

func (h *RecordHandler) ListRecords(c *gin.Context) {
	var req models.FetchRecordsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidQueryParam, err))
		return
	}

	pagination := utils.GetPaginationParams(c)
	req.Page = pagination.Page
	req.PerPage = pagination.PerPage

	records, total, appErr := h.recordService.GetRecords(c.Request.Context(), &req)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	var responses []*models.RecordResponse
	for _, record := range records {
		responses = append(responses, record.ToRecordResponse())
	}

	meta := utils.PaginationMetaData(pagination.Page, pagination.PerPage, total)
	utils.OKWithMeta(c, "Records retrieved successfully", responses, meta)
}

func (h *RecordHandler) UpdateRecord(c *gin.Context) {
	recordID := c.Param("id")
	if recordID == "" {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "Record ID is required"))
		return
	}

	var req models.UpdateRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidRequestBody, err))
		return
	}

	if err := validator.Validate(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.FieldValidationFailed, err))
		return
	}

	authData := middleware.GetAuthData(c)
	updateRecord := &models.UpdateRecord{
		RecordID:    recordID,
		Amount:      req.Amount,
		Description: req.Description,
		Tags:        req.Tags,
		UpdatedBy:   authData.UserID,
	}

	if req.Type != nil {
		rt := constants.RecordType(*req.Type)
		updateRecord.Type = &rt
	}
	if req.Category != nil {
		rc := constants.RecordCategory(*req.Category)
		updateRecord.Category = &rc
	}
	if req.Date != nil {
		t, err := time.Parse(constants.DATE_FORMAT, *req.Date)
		if err != nil {
			utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeMsg(apperrors.RecordValidationError, "Invalid date format, expected YYYY-MM-DD"))
			return
		}
		updateRecord.Date = &t
	}

	record, appErr := h.recordService.UpdateRecord(c.Request.Context(), updateRecord)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "Record updated successfully", record.ToRecordResponse())
}

func (h *RecordHandler) DeleteRecord(c *gin.Context) {
	recordID := c.Param("id")
	if recordID == "" {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "Record ID is required"))
		return
	}

	authData := middleware.GetAuthData(c)
	if appErr := h.recordService.DeleteRecord(c.Request.Context(), recordID, authData.UserID); appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "Record deleted successfully", nil)
}
