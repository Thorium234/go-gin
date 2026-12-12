package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {

	// Create a default Gin router

	router := gin.Default()

	// Define a route for the root path

	router.GET("/", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{

			"message": "Hello, Gin World!",
		})

	})

	// Run the server on port 8080

	router.Run(":8080")

}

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
