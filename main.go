// package main

// import (
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// )

// func main() {

// 	router := gin.Default()

// 	router.POST("/form", func(c *gin.Context) {
// 		username := c.PostForm("username")
// 		password := c.PostForm("password")

// 		// Using the variable satisfies the compiler
// 		hasPassword := len(password) > 0

// 		c.JSON(http.StatusOK, gin.H{
// 			"username":     username,
// 			"has_password": hasPassword,
// 			"status":       "form received",
// 		})
// 	})

// 	router.Run(":8080")

// }

/*
Understanding the Basic Structure

Let's break down the code example above:

    Importing Packages: We import the Gin framework and the standard HTTP package. TryDev Tools

    Creating a Router: gin.Default() creates a router with default middleware (Logger and Recovery).

    Defining Routes: router.GET("/", ...) defines what happens when a GET request is made to the root path.

    Handler Functions: The function passed to router.GET() is called when the route is matched.

    Context: The gin.Context parameter contains all the information about the request and provides methods to send responses.

    Sending Response: c.JSON() sends a JSON response with a specified HTTP status code.

    Starting the Server: router.Run(":8080") starts the server on the specified port.
*/
/*
package main

import (
	"net/http"

	"strconv"

	"github.com/gin-gonic/gin"
)

// Task represents a task with ID, title and status

type Task struct {
	ID int `json:"id"`

	Title string `json:"title"`

	Status string `json:"status"`
}

func main() {

	router := gin.Default()

	// In-memory task storage

	tasks := []Task{

		{ID: 1, Title: "Learn Go", Status: "in progress"},

		{ID: 2, Title: "Learn Gin", Status: "pending"},
	}

	// Get all tasks

	router.GET("/tasks", func(c *gin.Context) {

		c.JSON(http.StatusOK, tasks)

	})

	// Get a specific task

	router.GET("/tasks/:id", func(c *gin.Context) {

		idStr := c.Param("id")

		id, err := strconv.Atoi(idStr)

		if err != nil {

			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})

			return

		}

		for _, task := range tasks {

			if task.ID == id {

				c.JSON(http.StatusOK, task)

				return

			}

		}

		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})

	})

	// Create a new task

	router.POST("/tasks", func(c *gin.Context) {

		var newTask Task

		if err := c.ShouldBindJSON(&newTask); err != nil {

			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

			return

		}

		// Assign a new ID (in a real app, this would be handled differently)

		newTask.ID = len(tasks) + 1

		tasks = append(tasks, newTask)

		c.JSON(http.StatusCreated, newTask)

	})

	router.Run(":8080")

}
*/

// package main

// import (

//     "log"

//     "time"

//     "github.com/gin-gonic/gin"

// )

// // Logger is a middleware function that logs request details

// func Logger() gin.HandlerFunc {

//     return func(c *gin.Context) {

//         startTime := time.Now()

//         // Process request

//         c.Next()

//         // After request is processed

//         endTime := time.Now()

//         latency := endTime.Sub(startTime)

//         log.Printf("[%s] %s %s %v",

//             c.Request.Method,

//             c.Request.URL.Path,

//             c.ClientIP(),

//             latency,

//         )

//     }

// }

// func main() {

//     router := gin.New() // Create a new router without any middleware

//     // Use our custom logger middleware

//     router.Use(Logger())

//     // Recovery middleware recovers from any panics

//     router.Use(gin.Recovery())

//     router.GET("/", func(c *gin.Context) {

//         c.JSON(200, gin.H{

//             "message": "Hello, World!",

//         })

//     })

//     router.Run(":8080")

// }

package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// --- MODELS & VALIDATION ---

// 5. Validation added via Gin's `binding` struct tags
type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title" binding:"required,min=3,max=100"`
	Status string `json:"status" binding:"required,oneof=pending 'in progress' completed"`
}

type Comment struct {
	ID      int    `json:"id"`
	PostID  int    `json:"post_id"`
	Author  string `json:"author" binding:"required"`
	Content string `json:"content" binding:"required,min=2"`
}

type Post struct {
	ID       int       `json:"id"`
	Title    string    `json:"title" binding:"required,min=3"`
	Content  string    `json:"content" binding:"required"`
	Comments []Comment `json:"comments"`
}

type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

var jwtSecret = []byte("super-secret-dev-key-change-in-prod")

// --- MIDDLEWARES ---

// 2. API Key Middleware
func APIKeyMiddleware(validKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientKey := c.GetHeader("X-API-Key")
		if clientKey == "" || clientKey != validKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Missing or invalid X-API-Key header",
			})
			return
		}
		c.Next()
	}
}

// 4. JWT Authentication Middleware
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header must be Bearer <token>"})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			c.Set("username", claims["username"])
		}
		c.Next()
	}
}

func main() {
	router := gin.Default()

	// In-memory data stores
	tasks := []Task{
		{ID: 1, Title: "Learn Go", Status: "in progress"},
		{ID: 2, Title: "Learn Gin", Status: "pending"},
	}
	nextTaskID := 3

	posts := []Post{
		{
			ID:      1,
			Title:   "First Gin Post",
			Content: "Building REST APIs in Go is fast.",
			Comments: []Comment{
				{ID: 1, PostID: 1, Author: "Alice", Content: "Great post!"},
			},
		},
	}
	nextPostID := 2
	nextCommentID := 2

	// =========================================================================
	// 1 & 5. TASK API (Update, Delete, & Validation) + 2. API Key Middleware
	// =========================================================================
	taskGroup := router.Group("/tasks")
	taskGroup.Use(APIKeyMiddleware("my-secret-api-key"))
	{
		taskGroup.GET("", func(c *gin.Context) {
			c.JSON(http.StatusOK, tasks)
		})

		// Create with validation (5)
		taskGroup.POST("", func(c *gin.Context) {
			var newTask Task
			if err := c.ShouldBindJSON(&newTask); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"validation_error": err.Error()})
				return
			}
			newTask.ID = nextTaskID
			nextTaskID++
			tasks = append(tasks, newTask)
			c.JSON(http.StatusCreated, newTask)
		})

		// Update Task (1)
		taskGroup.PUT("/:id", func(c *gin.Context) {
			id, err := strconv.Atoi(c.Param("id"))
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
				return
			}

			var updated Task
			if err := c.ShouldBindJSON(&updated); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"validation_error": err.Error()})
				return
			}

			for i, t := range tasks {
				if t.ID == id {
					updated.ID = id
					tasks[i] = updated
					c.JSON(http.StatusOK, updated)
					return
				}
			}
			c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		})

		// Delete Task (1)
		taskGroup.DELETE("/:id", func(c *gin.Context) {
			id, err := strconv.Atoi(c.Param("id"))
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
				return
			}

			for i, t := range tasks {
				if t.ID == id {
					tasks = append(tasks[:i], tasks[i+1:]...)
					c.JSON(http.StatusOK, gin.H{"message": "Task deleted"})
					return
				}
			}
			c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		})
	}

	// =========================================================================
	// 4. JWT AUTHENTICATION ENDPOINT
	// =========================================================================
	router.POST("/login", func(c *gin.Context) {
		var input LoginInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Demo credential check
		if input.Username != "admin" || input.Password != "secret123" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"username": input.Username,
			"exp":      time.Now().Add(24 * time.Hour).Unix(),
		})

		tokenString, err := token.SignedString(jwtSecret)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"token": tokenString})
	})

	// =========================================================================
	// 3. BLOG API (Posts & Comments, protected by JWT)
	// =========================================================================
	blogGroup := router.Group("/posts")
	{
		// Public read endpoint
		blogGroup.GET("", func(c *gin.Context) {
			c.JSON(http.StatusOK, posts)
		})

		// Protected write endpoints using JWT middleware
		protected := blogGroup.Group("")
		protected.Use(JWTAuthMiddleware())
		{
			// Create a post
			protected.POST("", func(c *gin.Context) {
				var newPost Post
				if err := c.ShouldBindJSON(&newPost); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				newPost.ID = nextPostID
				newPost.Comments = []Comment{}
				nextPostID++
				posts = append(posts, newPost)
				c.JSON(http.StatusCreated, newPost)
			})

			// Add a comment to a specific post
			protected.POST("/:id/comments", func(c *gin.Context) {
				postID, err := strconv.Atoi(c.Param("id"))
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
					return
				}

				var newComment Comment
				if err := c.ShouldBindJSON(&newComment); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}

				for i, p := range posts {
					if p.ID == postID {
						newComment.ID = nextCommentID
						newComment.PostID = postID
						nextCommentID++
						posts[i].Comments = append(posts[i].Comments, newComment)
						c.JSON(http.StatusCreated, newComment)
						return
					}
				}
				c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
			})
		}
	}

	router.Run(":8080")
}

/*

How Each Feature Works & How to Test It


1. Task Validation & API Key Middleware

• Validation (binding tags): Title requires 3–100 characters, and Status only accepts pending, in progress, or completed.
• API Key Header: All /tasks routes require X-API-Key: my-secret-api-key.
• Test Update (PUT) and Delete (DELETE):bash
# Update task 1
curl -X PUT http://localhost:8080/tasks/1 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: my-secret-api-key" \
  -d '{"title":"Master Gin","status":"completed"}'

# Delete task 2
curl -X DELETE http://localhost:8080/tasks/2 \
  -H "X-API-Key: my-secret-api-key"
Use code with caution.

2. JWT Login & Protected Blog Endpoints

• Login to get a token:bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"secret123"}'
Use code with caution.
• Create a blog post & comment using the returned JWT:bash
# Replace <TOKEN> with the token from /login
curl -X POST http://localhost:8080/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"title":"JWT Security","content":"Middleware protects routes cleanly."}'

# Add a comment to post 1
curl -X POST http://localhost:8080/posts/1/comments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"author":"Paul","content":"Tested and working!"}'
*/
