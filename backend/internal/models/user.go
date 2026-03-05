package models

// User stores authenticated portal identity metadata.
type User struct {
	UserID           string   `json:"userId" dynamodbav:"userId"`
	Provider         string   `json:"provider" dynamodbav:"provider"`
	ProviderSubject  string   `json:"providerSubject" dynamodbav:"providerSubject"`
	Email            string   `json:"email" dynamodbav:"email"`
	EmailVerified    bool     `json:"emailVerified" dynamodbav:"emailVerified"`
	Name             string   `json:"name" dynamodbav:"name"`
	PictureURL       string   `json:"pictureUrl,omitempty" dynamodbav:"pictureUrl,omitempty"`
	HostedDomain     string   `json:"hostedDomain,omitempty" dynamodbav:"hostedDomain,omitempty"`
	OrgID            string   `json:"orgId" dynamodbav:"orgId"`
	WorkspaceID      string   `json:"workspaceId" dynamodbav:"workspaceId"`
	Role             string   `json:"role" dynamodbav:"role"`
	Scopes           []string `json:"scopes" dynamodbav:"scopes"`
	CreatedAt        int64    `json:"createdAt" dynamodbav:"createdAt"`
	UpdatedAt        int64    `json:"updatedAt" dynamodbav:"updatedAt"`
	LastLoginAt      int64    `json:"lastLoginAt" dynamodbav:"lastLoginAt"`
	IsActive         bool     `json:"isActive" dynamodbav:"isActive"`
	WorkspaceUserKey string   `json:"workspaceUserKey,omitempty" dynamodbav:"workspaceUserKey,omitempty"`
}

type GoogleSignInRequest struct {
	IDToken string `json:"idToken" binding:"required"`
}

type AuthUserResponse struct {
	UserID       string   `json:"userId"`
	Email        string   `json:"email"`
	Name         string   `json:"name"`
	PictureURL   string   `json:"pictureUrl,omitempty"`
	OrgID        string   `json:"orgId"`
	WorkspaceID  string   `json:"workspaceId"`
	Role         string   `json:"role"`
	Scopes       []string `json:"scopes"`
	LastLoginAt  int64    `json:"lastLoginAt"`
	EmailVerified bool    `json:"emailVerified"`
}

type GoogleSignInResponse struct {
	// #nosec G117 -- OAuth access token is intentionally returned to authenticated browser client.
	AccessToken string           `json:"accessToken"`
	TokenType   string           `json:"tokenType"`
	ExpiresAt   int64            `json:"expiresAt"`
	User        AuthUserResponse `json:"user"`
	Principal   Principal        `json:"principal"`
}

type SessionProfileResponse struct {
	User      AuthUserResponse `json:"user"`
	Principal Principal        `json:"principal"`
}

func ToAuthUserResponse(item *User) AuthUserResponse {
	if item == nil {
		return AuthUserResponse{}
	}
	return AuthUserResponse{
		UserID:        item.UserID,
		Email:         item.Email,
		Name:          item.Name,
		PictureURL:    item.PictureURL,
		OrgID:         item.OrgID,
		WorkspaceID:   item.WorkspaceID,
		Role:          item.Role,
		Scopes:        item.Scopes,
		LastLoginAt:   item.LastLoginAt,
		EmailVerified: item.EmailVerified,
	}
}
