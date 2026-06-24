package router

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"github.com/lengyue1084/gin-kit/api"
	"github.com/lengyue1084/gin-kit/internal/service"
	knowledgeService "github.com/lengyue1084/gin-kit/internal/service/knowledge"
	"github.com/lengyue1084/gin-kit/middleware"
)

var ProviderSet = wire.NewSet(NewApp, NewRouter)

func NewRouter(
	app *App,
	exampleService *service.ExampleService,
	knowledgeService *knowledgeService.KnowledgeService,
	ragService *knowledgeService.RAGService,
	reviewService *knowledgeService.ReviewService,
	progressService *knowledgeService.ProgressService,
	authService *service.AuthService,
	agentService *service.AgentService,
	workflowService *service.WorkflowService,
	mw *middleware.Middleware,
	jwtAuth *middleware.JWTAuth,
) *gin.Engine {
	app.app.GET("/health", func(c *gin.Context) {
		c.JSON(200, &api.HealthResponse{
			Status:  "ok",
			Service: "gin-kit",
		})
	})

	app.app.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	example := app.app.Group("/example")
	example.Use(mw.TimeoutMiddleware(time.Duration(app.timeout) * time.Second))
	{
		example.GET("", exampleService.List)
		example.POST("", exampleService.Create)
	}

	// ============ 认证路由（不需要JWT认证） ============
	passport := app.app.Group("/passport/web/email")
	{
		passport.POST("/register", authService.Register)
		passport.POST("/login", authService.Login)
	}

	account := app.app.Group("/passport/account")
	{
		account.POST("/info", authService.GetUserInfo)
		account.POST("/update_profile", authService.UpdateProfile)
		account.POST("/change_password", authService.ChangePassword)
	}

	// Token刷新（不需要认证）
	app.app.POST("/passport/web/refresh_token", authService.RefreshToken)

	// ============ 知识库路由（需要JWT认证） ============
	knowledge := app.app.Group("/api/knowledge")
	knowledge.Use(jwtAuth.Handler())
	{
		knowledge.POST("/create", knowledgeService.Create)
		knowledge.POST("/update", knowledgeService.Update)
		knowledge.POST("/delete", knowledgeService.Delete)
		knowledge.POST("/get", knowledgeService.Get)
		knowledge.POST("/list", knowledgeService.List)
		knowledge.POST("/update_config", knowledgeService.UpdateConfig)
	}

	// ============ 文档路由（需要JWT认证） ============
	document := app.app.Group("/api/knowledge/document")
	document.Use(jwtAuth.Handler())
	{
		document.POST("/create", knowledgeService.CreateDocument)
		document.POST("/delete", knowledgeService.DeleteDocument)
		document.POST("/update", knowledgeService.UpdateDocument)
		document.POST("/list", knowledgeService.ListDocument)
		document.POST("/resegment", knowledgeService.ResegmentDocument)
		document.POST("/progress/get", knowledgeService.GetDocumentProgress)
		document.POST("/process", progressService.ProcessDocumentWithSSE)
	}

	// ============ 进度 SSE 流路由（需要JWT认证） ============
	progress := app.app.Group("/api/knowledge/document/progress")
	progress.Use(jwtAuth.Handler())
	{
		progress.GET("/stream", progressService.StreamProgress)
	}

	// ============ 切片路由（需要JWT认证） ============
	slice := app.app.Group("/api/knowledge/slice")
	slice.Use(jwtAuth.Handler())
	{
		slice.POST("/list", knowledgeService.ListSlice)
		slice.POST("/update", knowledgeService.UpdateSlice)
		slice.POST("/delete", knowledgeService.DeleteSlice)
	}

	// ============ RAG 路由（需要JWT认证） ============
	rag := app.app.Group("/api/rag")
	rag.Use(jwtAuth.Handler())
	{
		rag.POST("/search", ragService.Search)
	}

	// ============ 审核路由（需要JWT认证） ============
	review := app.app.Group("/api/knowledge/review")
	review.Use(jwtAuth.Handler())
	{
		review.POST("/create", reviewService.CreateReview)
		review.POST("/mget", reviewService.MGetReview)
		review.POST("/save", reviewService.SaveReview)
		review.POST("/list", reviewService.ListReview)
		review.POST("/approve", reviewService.ApproveReview)
		review.POST("/reject", reviewService.RejectReview)
	}

	// ============ Agent/Bot 路由（需要JWT认证） ============
	agent := app.app.Group("/api/agent")
	agent.Use(jwtAuth.Handler())
	{
		agent.POST("/bot/create", agentService.CreateBot)
		agent.POST("/bot/update/:id", agentService.UpdateBot)
		agent.POST("/bot/delete/:id", agentService.DeleteBot)
		agent.POST("/bot/get/:id", agentService.GetBot)
		agent.POST("/bot/list", agentService.ListBots)
		agent.POST("/bot/publish/:id", agentService.PublishBot)

		agent.POST("/conversation/create", agentService.CreateConversation)
		agent.POST("/conversation/list", agentService.ListConversations)
		agent.POST("/conversation/:id/chat", agentService.Chat)
	}

	// ============ Workflow 路由（需要JWT认证） ============
	workflow := app.app.Group("/api/workflow")
	workflow.Use(jwtAuth.Handler())
	{
		workflow.POST("/create", workflowService.CreateWorkflow)
		workflow.POST("/update/:id", workflowService.UpdateWorkflow)
		workflow.POST("/delete/:id", workflowService.DeleteWorkflow)
		workflow.POST("/get/:id", workflowService.GetWorkflow)
		workflow.POST("/list", workflowService.ListWorkflows)
		workflow.POST("/publish/:id", workflowService.PublishWorkflow)
		workflow.POST("/execute/:id", workflowService.ExecuteWorkflow)
		workflow.POST("/logs", workflowService.ListWorkflowLogs)
	}

	app.app.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"message": "404 not found"})
	})

	return app.app
}
