package v1

import(
	"net/http"

	"chat/internal/model"
	"chat/internal/service"
	"chat/pkg/common/response"
	"chat/pkg/log"

	"github.com/gin-gonic/gin"
)


func Register(c *gin.Context) {
	var user model.User
	err := c.ShouldBindJSON(&user)
	if err != nil {
		c.JSON(http.StatusOK,response.FailMsg(err.Error()))
		return
	}
	err = service.UserService.Register(&user)
	if err != nil {
		log.Logger.Error("user register err: ", log.Any("user register err: ", err))
		c.JSON(http.StatusOK, response.FailMsg("用户注册失败"))
		return

	}
	c.JSON(http.StatusOK,response.SuccessMsg(user))
	

}

func Login(c *gin.Context) { 
	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
        c.JSON(http.StatusBadRequest, response.FailMsg("请求参数格式错误"))
        return
    }
	log.Logger.Debug("user", log.Any("user", user))
	ok, err := service.UserService.Login(&user)
	if !ok {
        if err != nil {
            log.Logger.Error("login system error", log.Any("err", err))
        }
        c.JSON(http.StatusUnauthorized, response.FailMsg("用户名或密码错误"))
        return
    }
    user.Password = "" 
    c.JSON(http.StatusOK, response.SuccessMsg(user))
}

func UpdateUser(c *gin.Context) { 
	var user model.User
	if err := c.ShouldBindJSON(&user) ; err != nil {
		c.JSON(http.StatusBadRequest, response.FailMsg("请求参数格式错误"))
		return
	}
	if err := service.UserService.Update(&user); err != nil {
		log.Logger.Error("update user error", log.Any("err", err))
		c.JSON(http.StatusInternalServerError, response.FailMsg("更新用户信息失败"))
		return
	}
	c.JSON(http.StatusOK, response.SuccessMsg("用户信息更新成功"))
}