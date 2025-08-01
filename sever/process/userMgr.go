package process
import(
	"fmt"
)

//因为UserMgr实例在服务器只有一个，很多地方都会使用到
//因此直接定义成一个全局变量
var(
	userMgr *UserMgr
)
type UserMgr struct{
	onlineUsers map[int]*UserProcess
}
//定义几个用户在线状态常量
const(
	UserOnline = iota
	UserOutline
)
//完成对userMgr的初始化任务
func init(){
	userMgr = &UserMgr{
		onlineUsers : make(map[int]*UserProcess , 1024),
	}
}

//完成对onlineUsers的增加
func (this *UserMgr) AddOnlineUsers(up *UserProcess){
	this.onlineUsers[up.UserId] = up
}

//删除
func (this *UserMgr) DelOnlineUsers(userId int){
	delete(this.onlineUsers , userId)
}

//返回所有在线用户
func (this *UserMgr) GetallOnlineUsers () map[int]*UserProcess{
	return this.onlineUsers
}

//查询，根据输入的id返回对应的值
func (this *UserMgr) GetOnlineUsersById(userId int) (up *UserProcess , err error){
	up , ok := this.onlineUsers[userId]
	if !ok{
		err = fmt.Errorf("查找用户%d不在线或不存在" , userId)
		return
	}
	return
}