package service

import (
	"flower-shop-backend/internal/model"
	"flower-shop-backend/internal/repository"
	"flower-shop-backend/pkg/util"
	"errors"
	"fmt"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService() *UserService {
	return &UserService{
		userRepo: repository.NewUserRepository(),
	}
}

type LoginReq struct {
	Code string `json:"code"`
}

type RegisterReq struct {
	Phone    string `json:"phone"`
	Code     string `json:"code"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

func (s *UserService) WechatLogin(req *LoginReq) (string, *model.User, error) {
	// 调用微信接口获取 openid
	openid, err := s.getOpenID(req.Code)
	if err != nil {
		return "", nil, err
	}

	// 查找用户
	user, err := s.userRepo.FindByOpenID(openid)
	if err != nil {
		// 用户不存在，返回错误让前端引导注册
		return "", nil, errors.New("user not found, please register first")
	}

	if user.Status == 0 {
		return "", nil, errors.New("user has been disabled")
	}

	// 生成 JWT token
	token, err := util.GenerateToken(user.ID, user.OpenID, user.Role)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *UserService) Register(req *RegisterReq) (string, *model.User, error) {
	// 验证短信验证码
	if err := s.verifySMSCode(req.Phone, req.Code); err != nil {
		return "", nil, err
	}

	// 检查手机号是否已注册
	existUser, _ := s.userRepo.FindByPhone(req.Phone)
	if existUser != nil {
		return "", nil, errors.New("phone already registered")
	}

	user := &model.User{
		Nickname:  req.Nickname,
		AvatarURL: req.Avatar,
		Phone:     req.Phone,
		Role:      "user",
		Status:    1,
	}

	if err := s.userRepo.Create(user); err != nil {
		return "", nil, err
	}

	// 生成 token
	token, err := util.GenerateToken(user.ID, "", user.Role)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *UserService) WechatRegister(code, nickname, avatar, phone, verifyCode string) (string, *model.User, error) {
	// 获取 openid
	openid, err := s.getOpenID(code)
	if err != nil {
		return "", nil, err
	}

	// 检查是否已存在
	existUser, _ := s.userRepo.FindByOpenID(openid)
	if existUser != nil {
		return "", nil, errors.New("user already exists")
	}

	// 验证短信验证码
	if err := s.verifySMSCode(phone, verifyCode); err != nil {
		return "", nil, err
	}

	user := &model.User{
		OpenID:    openid,
		Nickname:  nickname,
		AvatarURL: avatar,
		Phone:     phone,
		Role:      "user",
		Status:    1,
	}

	if err := s.userRepo.Create(user); err != nil {
		return "", nil, err
	}

	token, err := util.GenerateToken(user.ID, openid, user.Role)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *UserService) GetProfile(userID uint) (*model.User, error) {
	return s.userRepo.FindByID(userID)
}

func (s *UserService) UpdateProfile(userID uint, nickname, avatar string, gender int, birthday string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	if nickname != "" {
		user.Nickname = nickname
	}
	if avatar != "" {
		user.AvatarURL = avatar
	}
	user.Gender = gender
	user.Birthday = birthday

	return s.userRepo.Update(user)
}

func (s *UserService) BindPhone(userID uint, phone, code string) error {
	if err := s.verifySMSCode(phone, code); err != nil {
		return err
	}

	return s.userRepo.UpdatePhone(userID, phone)
}

func (s *UserService) CreateAddress(userID uint, contactName, phone, province, city, district, detail string, isDefault int) error {
	address := &model.Address{
		UserID:      userID,
		ContactName: contactName,
		Phone:       phone,
		Province:    province,
		City:        city,
		District:    district,
		Detail:      detail,
		IsDefault:   isDefault,
		Status:      1,
	}

	if isDefault == 1 {
		// 取消其他默认地址
		addresses, _ := s.userRepo.FindAddresses(userID)
		for _, addr := range addresses {
			if addr.IsDefault == 1 {
				addr.IsDefault = 0
				s.userRepo.UpdateAddress(&addr)
			}
		}
	}

	return s.userRepo.CreateAddress(address)
}

func (s *UserService) GetAddresses(userID uint) ([]model.Address, error) {
	return s.userRepo.FindAddresses(userID)
}

func (s *UserService) UpdateAddress(userID, id uint, contactName, phone, province, city, district, detail string, isDefault int) error {
	address, err := s.userRepo.FindAddressByID(id, userID)
	if err != nil {
		return err
	}

	if contactName != "" {
		address.ContactName = contactName
	}
	address.Phone = phone
	address.Province = province
	address.City = city
	address.District = district
	address.Detail = detail
	address.IsDefault = isDefault

	return s.userRepo.UpdateAddress(address)
}

func (s *UserService) DeleteAddress(userID, id uint) error {
	return s.userRepo.DeleteAddress(id, userID)
}

func (s *UserService) getOpenID(code string) (string, error) {
	// 这里应该调用微信接口获取 openid
	// 简化处理，实际应该调用微信 API
	return fmt.Sprintf("openid_%s", code), nil
}

func (s *UserService) verifySMSCode(phone, code string) error {
	// 这里应该验证短信验证码
	// 简化处理
	if code != "123456" {
		return errors.New("invalid verification code")
	}
	return nil
}
