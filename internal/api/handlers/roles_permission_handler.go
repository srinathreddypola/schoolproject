package handlers

import "github.com/gin-gonic/gin"

type RolesPermissionHandler struct {
}

func NewRolesPermissionHandler() *RolesPermissionHandler {
	return &RolesPermissionHandler{}
}

func (handler *RolesPermissionHandler) CreateRole(c *gin.Context) {

}

func (handler *RolesPermissionHandler) CreatePermission(c *gin.Context) {

}

func (handler *RolesPermissionHandler) AssignPermissionToRole(c *gin.Context) {

}

func (handler *RolesPermissionHandler) UpdateRoleById(c *gin.Context) {

}

func (handler *RolesPermissionHandler) UpdateRolePermissionById(c *gin.Context) {

}

func (handler *RolesPermissionHandler) GetPermissionForRole(c *gin.Context) {

}

func (handler *RolesPermissionHandler) DeleteRoleById(c *gin.Context) {

}

func (handler *RolesPermissionHandler) DeletePermissionById(c *gin.Context) {

}
