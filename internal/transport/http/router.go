package httptransport

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry012/internal/application"
	appmw "github.com/wyw14/cry012/internal/middleware"
	"go.uber.org/zap"
)

func Router(h *Handler, tokens application.TokenManager, logger *zap.Logger, timeout time.Duration, origins []string) *gin.Engine {
	r := gin.New()
	r.Use(appmw.RequestID(), appmw.Recover(logger), appmw.Logger(logger), appmw.SecurityHeaders(), appmw.CORS(origins), appmw.Timeout(timeout))
	r.GET("/healthz", h.Health)
	r.GET("/readyz", h.Readiness)
	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register", h.Register)
		v1.POST("/auth/login", h.Login)
		v1.POST("/auth/refresh", h.Refresh)
		v1.POST("/auth/logout", h.Logout)
	}
	secured := v1.Group("")
	secured.Use(appmw.Auth(tokens))
	{
		secured.POST("/projects", h.CreateProject)
		secured.POST("/projects/:projectID/invitations", h.Invite)
		secured.POST("/invitations/:invitationID/accept", h.AcceptInvitation)
		secured.POST("/projects/:projectID/transfer", h.TransferOwnership)
		secured.POST("/projects/:projectID/tasks", h.CreateTask)
		secured.GET("/projects/:projectID/tasks", h.SearchTasks)
		secured.GET("/projects/:projectID/activity", h.Activity)
		secured.GET("/projects/:projectID/stats", h.ProjectStats)
		secured.PATCH("/tasks/:taskID/status", h.TransitionTask)
		secured.POST("/tasks/:taskID/comments", h.Comment)
		secured.GET("/admin/stats", h.AdminStats)
	}
	return r
}
