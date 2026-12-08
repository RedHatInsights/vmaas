package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redhatinsights/vmaas-lib/vmaas"
	"github.com/redhatinsights/vmaas/base/core"
	"github.com/redhatinsights/vmaas/base/utils"
)

// UnpatchedPackagesPostHandler godoc
//
//	@Summary		Get unfixed CVEs by package, CPE, and module stream
//	@Description	Returns paginated unfixed package/CVE associations.
//	@Accept			json
//	@Produce		json
//	@Param			request	body		vmaas.UnpatchedPackagesRequest	true	"unpatched package filters"
//	@Success		200		{object}	vmaas.UnpatchedPackages
//	@Failure		400,500,503	{object}	utils.ErrorResponse
//	@Router			/unpatched_packages [post]
func UnpatchedPackagesPostHandler(c *gin.Context) {
	if !isCacheLoaded(c) {
		return
	}

	req := vmaas.UnpatchedPackagesRequest{}
	if err := bindValidateJSON(c, &req); err != nil {
		utils.LogAndRespBadRequest(c, err)
		return
	}

	res, err := core.VmaasAPI.UnpatchedPackages(&req)
	if err != nil {
		utils.LogAndRespError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
