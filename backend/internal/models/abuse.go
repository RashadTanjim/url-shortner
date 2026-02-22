package models

// BlockedDomain stores hard denylist entries.
type BlockedDomain struct {
	DomainName string `json:"domainName" dynamodbav:"domainName"`
	Reason     string `json:"reason" dynamodbav:"reason"`
	CreatedAt  int64  `json:"createdAt" dynamodbav:"createdAt"`
	CreatedBy  string `json:"createdBy" dynamodbav:"createdBy"`
}

type AddBlockedDomainRequest struct {
	DomainName string `json:"domainName" binding:"required"`
	Reason     string `json:"reason" binding:"required"`
}

// URLRiskAssessment captures output from abuse and reputation checks.
type URLRiskAssessment struct {
	Allowed      bool     `json:"allowed"`
	RiskScore    int      `json:"riskScore"`
	Reasons      []string `json:"reasons"`
	SourceDomain string   `json:"sourceDomain"`
}
