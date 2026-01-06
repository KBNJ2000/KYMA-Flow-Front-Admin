package graphql

import (
	"context"
	"fmt"
	"time"

	"github.com/devplatform/gitea-service/internal/config"
	"github.com/devplatform/gitea-service/internal/gitea"
	"github.com/devplatform/gitea-service/internal/ldap"
	"github.com/devplatform/gitea-service/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/graphql-go/graphql"
	"github.com/sirupsen/logrus"
)

// Schema represents the GraphQL schema
type Schema struct {
	schema       graphql.Schema
	giteaService *gitea.Service
	ldapClient   *ldap.Client
	giteaClient  *gitea.Client
	config       *config.Config
	logger       *logrus.Logger
}

// JWT Claims (must match LDAP Manager for token validation)
type Claims struct {
	UID        string `json:"uid"`
	Mail       string `json:"mail"`
	Department string `json:"department"`
	jwt.RegisteredClaims
}

// NewSchema creates a new GraphQL schema
func NewSchema(giteaService *gitea.Service, ldapClient *ldap.Client, giteaClient *gitea.Client, cfg *config.Config, logger *logrus.Logger) *Schema {
	s := &Schema{
		giteaService: giteaService,
		ldapClient:   ldapClient,
		giteaClient:  giteaClient,
		config:       cfg,
		logger:       logger,
	}

	// Define types
	giteaRepoType := s.defineGiteaRepositoryType()
	repoStatsType := s.defineRepositoryStatsType()
	healthType := s.defineHealthType()
	paginatedReposType := s.definePaginatedRepositoriesType(giteaRepoType)
	branchType := s.defineBranchType()
	commitType := s.defineCommitType()
	tagType := s.defineTagType()

	// Define PR types
	pullRequestType, prCommentType, prReviewType, prFileType, _, _, _ := s.definePRTypes()

	// Define User Sync types
	giteaUserType := s.defineGiteaUserType()

	// Define Issue types
	issueUserType := s.defineIssueUserType()
	issueLabelType := s.defineIssueLabelType()
	issueMilestoneType := s.defineIssueMilestoneType()
	issueType := s.defineIssueType(issueUserType, issueLabelType, issueMilestoneType)
	issueCommentType := s.defineIssueCommentType(issueUserType)

	// Define root query
	queryType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"listRepositories": &graphql.Field{
				Type: paginatedReposType,
				Args: graphql.FieldConfigArgument{
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 10,
						Description:  "Number of items per page (default: 10, max: 100)",
					},
					"offset": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 0,
						Description:  "Number of items to skip",
					},
				},
				Resolve: s.resolveListRepositories,
			},
			"searchRepositories": &graphql.Field{
				Type: paginatedReposType,
				Args: graphql.FieldConfigArgument{
					"query": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Search query string",
					},
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 10,
						Description:  "Number of items per page (default: 10, max: 100)",
					},
					"offset": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 0,
						Description:  "Number of items to skip",
					},
				},
				Resolve: s.resolveSearchRepositories,
			},
			"getRepository": &graphql.Field{
				Type: giteaRepoType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"name": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
				},
				Resolve: s.resolveGetRepository,
			},
			"myRepositories": &graphql.Field{
				Type: paginatedReposType,
				Args: graphql.FieldConfigArgument{
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 10,
						Description:  "Number of items per page",
					},
					"offset": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 0,
						Description:  "Number of items to skip",
					},
				},
				Resolve: s.resolveMyRepositories,
			},
			"repositoryStats": &graphql.Field{
				Type:    repoStatsType,
				Resolve: s.resolveRepositoryStats,
			},
			"health": &graphql.Field{
				Type:    healthType,
				Resolve: s.resolveHealth,
			},
			"listBranches": &graphql.Field{
				Type: graphql.NewList(branchType),
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"page": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 1,
						Description:  "Page number (default: 1)",
					},
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 100,
						Description:  "Items per page (default: 100, max: 500)",
					},
				},
				Resolve: s.resolveListBranches,
			},
			"getBranch": &graphql.Field{
				Type: branchType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"branch": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Branch name",
					},
				},
				Resolve: s.resolveGetBranch,
			},
			"listCommits": &graphql.Field{
				Type: graphql.NewList(commitType),
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"sha": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "SHA or branch name (optional)",
					},
					"path": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "File path to filter commits (optional)",
					},
					"page": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 1,
						Description:  "Page number (default: 1)",
					},
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 50,
						Description:  "Items per page (default: 50, max: 100)",
					},
				},
				Resolve: s.resolveListCommits,
			},
			"getCommit": &graphql.Field{
				Type: commitType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"sha": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Commit SHA",
					},
				},
				Resolve: s.resolveGetCommit,
			},
			"listTags": &graphql.Field{
				Type: graphql.NewList(tagType),
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"page": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 1,
						Description:  "Page number (default: 1)",
					},
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 50,
						Description:  "Items per page (default: 50, max: 100)",
					},
				},
				Resolve: s.resolveListTags,
			},
			"listPullRequests": &graphql.Field{
				Type: graphql.NewList(pullRequestType),
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"state": &graphql.ArgumentConfig{
						Type:         graphql.String,
						DefaultValue: "open",
						Description:  "State: open, closed, all",
					},
					"page": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 1,
						Description:  "Page number",
					},
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 30,
						Description:  "Items per page",
					},
				},
				Resolve: s.resolveListPullRequests,
			},
			"getPullRequest": &graphql.Field{
				Type: pullRequestType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"number": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.Int),
						Description: "Pull request number",
					},
				},
				Resolve: s.resolveGetPullRequest,
			},
			"listPRComments": &graphql.Field{
				Type: graphql.NewList(prCommentType),
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"number": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.Int),
						Description: "Pull request number",
					},
					"page": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 1,
						Description:  "Page number (default: 1)",
					},
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 30,
						Description:  "Items per page (default: 30, max: 100)",
					},
				},
				Resolve: s.resolveListPRComments,
			},
			"listPRReviews": &graphql.Field{
				Type: graphql.NewList(prReviewType),
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"number": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.Int),
						Description: "Pull request number",
					},
					"page": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 1,
						Description:  "Page number (default: 1)",
					},
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 30,
						Description:  "Items per page (default: 30, max: 100)",
					},
				},
				Resolve: s.resolveListPRReviews,
			},
			"listPRFiles": &graphql.Field{
				Type: graphql.NewList(prFileType),
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"number": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.Int),
						Description: "Pull request number",
					},
					"page": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 1,
						Description:  "Page number (default: 1)",
					},
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 100,
						Description:  "Items per page (default: 100, max: 500)",
					},
				},
				Resolve: s.resolveListPRFiles,
			},
			"getPRDiff": &graphql.Field{
				Type: graphql.String,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"number": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.Int),
						Description: "Pull request number",
					},
				},
				Resolve: s.resolveGetPRDiff,
			},
			"isPRMerged": &graphql.Field{
				Type: graphql.Boolean,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"number": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.Int),
						Description: "Pull request number",
					},
				},
				Resolve: s.resolveIsPRMerged,
			},
			// User Sync Queries
			"giteaUser": &graphql.Field{
				Type: giteaUserType,
				Args: graphql.FieldConfigArgument{
					"username": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Gitea username",
					},
				},
				Resolve: s.resolveGetGiteaUser,
			},
			"searchGiteaUsers": &graphql.Field{
				Type: graphql.NewList(giteaUserType),
				Args: graphql.FieldConfigArgument{
					"query": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Search query",
					},
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 10,
						Description:  "Number of results",
					},
				},
				Resolve: s.resolveSearchGiteaUsers,
			},
			// Issue Queries
			"listIssues": &graphql.Field{
				Type: graphql.NewList(issueType),
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Repository owner",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"state": &graphql.ArgumentConfig{
						Type:         graphql.String,
						DefaultValue: "open",
						Description:  "Issue state: open, closed, all",
					},
					"labels": &graphql.ArgumentConfig{
						Type:        graphql.NewList(graphql.String),
						Description: "Filter by labels",
					},
					"page": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 1,
					},
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 30,
					},
				},
				Resolve: s.resolveListIssues,
			},
			"getIssue": &graphql.Field{
				Type: issueType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"repo": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"number": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.Int),
					},
				},
				Resolve: s.resolveGetIssue,
			},
			"listIssueComments": &graphql.Field{
				Type: graphql.NewList(issueCommentType),
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"repo": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"number": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.Int),
					},
				},
				Resolve: s.resolveListIssueComments,
			},
			"listLabels": &graphql.Field{
				Type: graphql.NewList(issueLabelType),
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"repo": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"page": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 1,
					},
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 30,
					},
				},
				Resolve: s.resolveListLabels,
			},
			"listMilestones": &graphql.Field{
				Type: graphql.NewList(issueMilestoneType),
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"repo": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"state": &graphql.ArgumentConfig{
						Type:         graphql.String,
						DefaultValue: "open",
					},
					"page": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 1,
					},
					"limit": &graphql.ArgumentConfig{
						Type:         graphql.Int,
						DefaultValue: 30,
					},
				},
				Resolve: s.resolveListMilestones,
			},
		},
	})

	// Define root mutation
	mutationType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Mutation",
		Fields: graphql.Fields{
			"deleteRepository": &graphql.Field{
				Type: graphql.Boolean,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"name": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
				},
				Resolve: s.resolveDeleteRepository,
			},
			"updateRepository": &graphql.Field{
				Type: giteaRepoType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"name": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"description": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Repository description",
					},
					"private": &graphql.ArgumentConfig{
						Type:        graphql.Boolean,
						Description: "Make repository private",
					},
					"defaultBranch": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Default branch name",
					},
				},
				Resolve: s.resolveUpdateRepository,
			},
			"createRepository": &graphql.Field{
				Type: giteaRepoType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Repository owner (optional, defaults to configured admin user)",
					},
					"name": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"description": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Repository description",
					},
					"private": &graphql.ArgumentConfig{
						Type:         graphql.Boolean,
						DefaultValue: false,
						Description:  "Make repository private",
					},
					"autoInit": &graphql.ArgumentConfig{
						Type:         graphql.Boolean,
						DefaultValue: true,
						Description:  "Initialize with README",
					},
					"gitignores": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Gitignore template (e.g., Go, Python)",
					},
					"license": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "License template (e.g., MIT, Apache-2.0)",
					},
					"readme": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "README template",
					},
					"defaultBranch": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Default branch name",
					},
				},
				Resolve: s.resolveCreateRepository,
			},
			"migrateRepository": &graphql.Field{
				Type: giteaRepoType,
				Args: graphql.FieldConfigArgument{
					"cloneAddr": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "URL of repository to migrate",
					},
					"repoName": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Name for new repository",
					},
					"repoOwner": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Owner of the new repository",
					},
					"mirror": &graphql.ArgumentConfig{
						Type:         graphql.Boolean,
						DefaultValue: false,
						Description:  "Create as mirror repository",
					},
					"private": &graphql.ArgumentConfig{
						Type:         graphql.Boolean,
						DefaultValue: false,
						Description:  "Make repository private",
					},
					"description": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Repository description",
					},
					"wiki": &graphql.ArgumentConfig{
						Type:         graphql.Boolean,
						DefaultValue: true,
						Description:  "Migrate wiki",
					},
					"milestones": &graphql.ArgumentConfig{
						Type:         graphql.Boolean,
						DefaultValue: true,
						Description:  "Migrate milestones",
					},
					"labels": &graphql.ArgumentConfig{
						Type:         graphql.Boolean,
						DefaultValue: true,
						Description:  "Migrate labels",
					},
					"issues": &graphql.ArgumentConfig{
						Type:         graphql.Boolean,
						DefaultValue: true,
						Description:  "Migrate issues",
					},
					"pullRequests": &graphql.ArgumentConfig{
						Type:         graphql.Boolean,
						DefaultValue: true,
						Description:  "Migrate pull requests",
					},
					"releases": &graphql.ArgumentConfig{
						Type:         graphql.Boolean,
						DefaultValue: true,
						Description:  "Migrate releases",
					},
					"authUsername": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Authentication username (for private repos)",
					},
					"authPassword": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Authentication password (for private repos)",
					},
					"authToken": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Authentication token (for private repos)",
					},
					"service": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Source service: github, gitlab, gitea, gogs",
					},
				},
				Resolve: s.resolveMigrateRepository,
			},
			"forkRepository": &graphql.Field{
				Type: giteaRepoType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"organization": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Organization to fork to (optional)",
					},
				},
				Resolve: s.resolveForkRepository,
			},
			"createBranch": &graphql.Field{
				Type: branchType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"branchName": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "New branch name",
					},
					"oldBranchName": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Source branch name",
					},
				},
				Resolve: s.resolveCreateBranch,
			},
			"deleteBranch": &graphql.Field{
				Type: graphql.Boolean,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"branch": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Branch name to delete",
					},
				},
				Resolve: s.resolveDeleteBranch,
			},
			"createTag": &graphql.Field{
				Type: tagType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"tagName": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Tag name",
					},
					"target": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Target commit SHA or branch",
					},
					"message": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Tag message",
					},
				},
				Resolve: s.resolveCreateTag,
			},
			"deleteTag": &graphql.Field{
				Type: graphql.Boolean,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"tag": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Tag name to delete",
					},
				},
				Resolve: s.resolveDeleteTag,
			},
			"createPullRequest": &graphql.Field{
				Type: pullRequestType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"title": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Pull request title",
					},
					"body": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Pull request description",
					},
					"head": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Source branch name",
					},
					"base": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Target branch name",
					},
				},
				Resolve: s.resolveCreatePullRequest,
			},
			"updatePullRequest": &graphql.Field{
				Type: pullRequestType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"number": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.Int),
						Description: "Pull request number",
					},
					"title": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Pull request title",
					},
					"body": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Pull request description",
					},
					"state": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "State: open, closed",
					},
				},
				Resolve: s.resolveUpdatePullRequest,
			},
			"mergePullRequest": &graphql.Field{
				Type: graphql.Boolean,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"number": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.Int),
						Description: "Pull request number",
					},
					"method": &graphql.ArgumentConfig{
						Type:         graphql.String,
						DefaultValue: "merge",
						Description:  "Merge method: merge, rebase, rebase-merge, squash",
					},
					"deleteBranchAfterMerge": &graphql.ArgumentConfig{
						Type:         graphql.Boolean,
						DefaultValue: false,
						Description:  "Delete source branch after merge",
					},
				},
				Resolve: s.resolveMergePullRequest,
			},
			"createPRComment": &graphql.Field{
				Type: prCommentType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"number": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.Int),
						Description: "Pull request number",
					},
					"body": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Comment text",
					},
				},
				Resolve: s.resolveCreatePRComment,
			},
			"createPRReview": &graphql.Field{
				Type: prReviewType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository owner username",
					},
					"repo": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Repository name",
					},
					"number": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.Int),
						Description: "Pull request number",
					},
					"event": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "Review type: APPROVE, REQUEST_CHANGES, COMMENT",
					},
					"body": &graphql.ArgumentConfig{
						Type:        graphql.String,
						Description: "Review comment",
					},
				},
				Resolve: s.resolveCreatePRReview,
			},
			// User Sync Mutations
			"syncLDAPUser": &graphql.Field{
				Type: giteaUserType,
				Args: graphql.FieldConfigArgument{
					"uid": &graphql.ArgumentConfig{
						Type:        graphql.NewNonNull(graphql.String),
						Description: "LDAP user UID",
					},
					"defaultPassword": &graphql.ArgumentConfig{
						Type:         graphql.String,
						DefaultValue: "changeme123",
						Description:  "Default password for new Gitea users",
					},
				},
				Resolve: s.resolveSyncLDAPUser,
			},
			"syncAllLDAPUsers": &graphql.Field{
				Type: graphql.NewList(giteaUserType),
				Args: graphql.FieldConfigArgument{
					"defaultPassword": &graphql.ArgumentConfig{
						Type:         graphql.String,
						DefaultValue: "changeme123",
						Description:  "Default password for new Gitea users",
					},
				},
				Resolve: s.resolveSyncAllLDAPUsers,
			},
			// Issue Mutations
			"createIssue": &graphql.Field{
				Type: issueType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"repo": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"title": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"body": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"assignees": &graphql.ArgumentConfig{
						Type: graphql.NewList(graphql.String),
					},
					"labels": &graphql.ArgumentConfig{
						Type: graphql.NewList(graphql.Int),
					},
					"milestone": &graphql.ArgumentConfig{
						Type: graphql.Int,
					},
				},
				Resolve: s.resolveCreateIssue,
			},
			"updateIssue": &graphql.Field{
				Type: issueType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"repo": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"number": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.Int),
					},
					"title": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"body": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"state": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"assignees": &graphql.ArgumentConfig{
						Type: graphql.NewList(graphql.String),
					},
					"labels": &graphql.ArgumentConfig{
						Type: graphql.NewList(graphql.Int),
					},
					"milestone": &graphql.ArgumentConfig{
						Type: graphql.Int,
					},
				},
				Resolve: s.resolveUpdateIssue,
			},
			"createIssueComment": &graphql.Field{
				Type: issueCommentType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"repo": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"number": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.Int),
					},
					"body": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
				},
				Resolve: s.resolveCreateIssueComment,
			},
			"createLabel": &graphql.Field{
				Type: issueLabelType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"repo": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"name": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"color": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"description": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
				},
				Resolve: s.resolveCreateLabel,
			},
			"createMilestone": &graphql.Field{
				Type: issueMilestoneType,
				Args: graphql.FieldConfigArgument{
					"owner": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"repo": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"title": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"description": &graphql.ArgumentConfig{
						Type: graphql.String,
					},
					"state": &graphql.ArgumentConfig{
						Type:         graphql.String,
						DefaultValue: "open",
					},
				},
				Resolve: s.resolveCreateMilestone,
			},
		},
	})

	// Create schema
	schemaConfig := graphql.SchemaConfig{
		Query:    queryType,
		Mutation: mutationType,
	}

	schema, err := graphql.NewSchema(schemaConfig)
	if err != nil {
		logger.WithError(err).Fatal("Failed to create schema")
	}

	s.schema = schema
	return s
}

// GetSchema returns the GraphQL schema
func (s *Schema) GetSchema() graphql.Schema {
	return s.schema
}

// Type Definitions

func (s *Schema) defineGiteaRepositoryType() *graphql.Object {
	ownerType := graphql.NewObject(graphql.ObjectConfig{
		Name: "RepositoryOwner",
		Fields: graphql.Fields{
			"id":        &graphql.Field{Type: graphql.Int},
			"login":     &graphql.Field{Type: graphql.String},
			"fullName":  &graphql.Field{Type: graphql.String},
			"email":     &graphql.Field{Type: graphql.String},
			"avatarUrl": &graphql.Field{Type: graphql.String},
		},
	})

	return graphql.NewObject(graphql.ObjectConfig{
		Name: "GiteaRepository",
		Fields: graphql.Fields{
			"id":            &graphql.Field{Type: graphql.Int},
			"name":          &graphql.Field{Type: graphql.String},
			"fullName":      &graphql.Field{Type: graphql.String},
			"description":   &graphql.Field{Type: graphql.String},
			"private":       &graphql.Field{Type: graphql.Boolean},
			"fork":          &graphql.Field{Type: graphql.Boolean},
			"htmlUrl":       &graphql.Field{Type: graphql.String},
			"sshUrl":        &graphql.Field{Type: graphql.String},
			"cloneUrl":      &graphql.Field{Type: graphql.String},
			"defaultBranch": &graphql.Field{Type: graphql.String},
			"language":      &graphql.Field{Type: graphql.String},
			"stars":         &graphql.Field{Type: graphql.Int},
			"forks":         &graphql.Field{Type: graphql.Int},
			"size":          &graphql.Field{Type: graphql.Int},
			"createdAt":     &graphql.Field{Type: graphql.String},
			"updatedAt":     &graphql.Field{Type: graphql.String},
			"owner":         &graphql.Field{Type: ownerType},
		},
	})
}

func (s *Schema) defineRepositoryStatsType() *graphql.Object {
	languageDistType := graphql.NewObject(graphql.ObjectConfig{
		Name: "LanguageDistribution",
		Fields: graphql.Fields{
			"language": &graphql.Field{Type: graphql.String},
			"count":    &graphql.Field{Type: graphql.Int},
		},
	})

	return graphql.NewObject(graphql.ObjectConfig{
		Name: "RepositoryStats",
		Fields: graphql.Fields{
			"totalCount":   &graphql.Field{Type: graphql.Int},
			"privateCount": &graphql.Field{Type: graphql.Int},
			"publicCount":  &graphql.Field{Type: graphql.Int},
			"languages":    &graphql.Field{Type: graphql.NewList(languageDistType)},
		},
	})
}

func (s *Schema) defineHealthType() *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{
		Name: "HealthStatus",
		Fields: graphql.Fields{
			"status":      &graphql.Field{Type: graphql.String},
			"timestamp":   &graphql.Field{Type: graphql.Int},
			"gitea":       &graphql.Field{Type: graphql.Boolean},
			"ldapManager": &graphql.Field{Type: graphql.Boolean},
		},
	})
}

func (s *Schema) definePaginatedRepositoriesType(repoType *graphql.Object) *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{
		Name: "PaginatedRepositories",
		Fields: graphql.Fields{
			"items": &graphql.Field{
				Type:        graphql.NewList(repoType),
				Description: "List of repositories",
			},
			"total": &graphql.Field{
				Type:        graphql.Int,
				Description: "Total number of repositories",
			},
			"limit": &graphql.Field{
				Type:        graphql.Int,
				Description: "Number of items per page",
			},
			"offset": &graphql.Field{
				Type:        graphql.Int,
				Description: "Number of items skipped",
			},
			"hasMore": &graphql.Field{
				Type:        graphql.Boolean,
				Description: "Whether there are more items",
			},
		},
	})
}

func (s *Schema) defineBranchType() *graphql.Object {
	commitMetaType := graphql.NewObject(graphql.ObjectConfig{
		Name: "CommitMeta",
		Fields: graphql.Fields{
			"sha":     &graphql.Field{Type: graphql.String},
			"url":     &graphql.Field{Type: graphql.String},
			"created": &graphql.Field{Type: graphql.String},
		},
	})

	return graphql.NewObject(graphql.ObjectConfig{
		Name: "Branch",
		Fields: graphql.Fields{
			"name":              &graphql.Field{Type: graphql.String},
			"commit":            &graphql.Field{Type: commitMetaType},
			"protected":         &graphql.Field{Type: graphql.Boolean},
			"requiredApprovals": &graphql.Field{Type: graphql.Int},
		},
	})
}

func (s *Schema) defineCommitType() *graphql.Object {
	treeRefType := graphql.NewObject(graphql.ObjectConfig{
		Name: "TreeRef",
		Fields: graphql.Fields{
			"sha": &graphql.Field{Type: graphql.String},
			"url": &graphql.Field{Type: graphql.String},
		},
	})

	gitUserType := graphql.NewObject(graphql.ObjectConfig{
		Name: "GitUser",
		Fields: graphql.Fields{
			"name":  &graphql.Field{Type: graphql.String},
			"email": &graphql.Field{Type: graphql.String},
			"date":  &graphql.Field{Type: graphql.String},
		},
	})

	commitDetailType := graphql.NewObject(graphql.ObjectConfig{
		Name: "CommitDetail",
		Fields: graphql.Fields{
			"message":   &graphql.Field{Type: graphql.String},
			"tree":      &graphql.Field{Type: treeRefType},
			"author":    &graphql.Field{Type: gitUserType},
			"committer": &graphql.Field{Type: gitUserType},
		},
	})

	return graphql.NewObject(graphql.ObjectConfig{
		Name: "Commit",
		Fields: graphql.Fields{
			"sha":       &graphql.Field{Type: graphql.String},
			"url":       &graphql.Field{Type: graphql.String},
			"commit":    &graphql.Field{Type: commitDetailType},
			"author":    &graphql.Field{Type: gitUserType},
			"committer": &graphql.Field{Type: gitUserType},
		},
	})
}

func (s *Schema) defineTagType() *graphql.Object {
	commitMetaType := graphql.NewObject(graphql.ObjectConfig{
		Name: "TagCommitMeta",
		Fields: graphql.Fields{
			"sha":     &graphql.Field{Type: graphql.String},
			"url":     &graphql.Field{Type: graphql.String},
			"created": &graphql.Field{Type: graphql.String},
		},
	})

	return graphql.NewObject(graphql.ObjectConfig{
		Name: "Tag",
		Fields: graphql.Fields{
			"name":       &graphql.Field{Type: graphql.String},
			"message":    &graphql.Field{Type: graphql.String},
			"commit":     &graphql.Field{Type: commitMetaType},
			"zipballUrl": &graphql.Field{Type: graphql.String},
			"tarballUrl": &graphql.Field{Type: graphql.String},
		},
	})
}

func (s *Schema) defineGiteaUserType() *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{
		Name: "GiteaUser",
		Fields: graphql.Fields{
			"id":        &graphql.Field{Type: graphql.Int},
			"username":  &graphql.Field{Type: graphql.String},
			"fullName":  &graphql.Field{Type: graphql.String},
			"email":     &graphql.Field{Type: graphql.String},
			"avatarUrl": &graphql.Field{Type: graphql.String},
			"isAdmin":   &graphql.Field{Type: graphql.Boolean},
			"active":    &graphql.Field{Type: graphql.Boolean},
		},
	})
}

func (s *Schema) defineIssueUserType() *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{
		Name: "IssueUser",
		Fields: graphql.Fields{
			"id":        &graphql.Field{Type: graphql.Int},
			"login":     &graphql.Field{Type: graphql.String},
			"fullName":  &graphql.Field{Type: graphql.String},
			"email":     &graphql.Field{Type: graphql.String},
			"avatarUrl": &graphql.Field{Type: graphql.String},
		},
	})
}

func (s *Schema) defineIssueLabelType() *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{
		Name: "IssueLabel",
		Fields: graphql.Fields{
			"id":    &graphql.Field{Type: graphql.Int},
			"name":  &graphql.Field{Type: graphql.String},
			"color": &graphql.Field{Type: graphql.String},
		},
	})
}

func (s *Schema) defineIssueMilestoneType() *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{
		Name: "IssueMilestone",
		Fields: graphql.Fields{
			"id":          &graphql.Field{Type: graphql.Int},
			"title":       &graphql.Field{Type: graphql.String},
			"description": &graphql.Field{Type: graphql.String},
			"state":       &graphql.Field{Type: graphql.String},
		},
	})
}

func (s *Schema) defineIssueType(issueUserType, issueLabelType, issueMilestoneType *graphql.Object) *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{
		Name: "Issue",
		Fields: graphql.Fields{
			"id":        &graphql.Field{Type: graphql.Int},
			"number":    &graphql.Field{Type: graphql.Int},
			"title":     &graphql.Field{Type: graphql.String},
			"body":      &graphql.Field{Type: graphql.String},
			"state":     &graphql.Field{Type: graphql.String},
			"user":      &graphql.Field{Type: issueUserType},
			"labels":    &graphql.Field{Type: graphql.NewList(issueLabelType)},
			"milestone": &graphql.Field{Type: issueMilestoneType},
			"createdAt": &graphql.Field{Type: graphql.String},
			"updatedAt": &graphql.Field{Type: graphql.String},
		},
	})
}

func (s *Schema) defineIssueCommentType(issueUserType *graphql.Object) *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{
		Name: "IssueComment",
		Fields: graphql.Fields{
			"id":        &graphql.Field{Type: graphql.Int},
			"body":      &graphql.Field{Type: graphql.String},
			"user":      &graphql.Field{Type: issueUserType},
			"createdAt": &graphql.Field{Type: graphql.String},
			"updatedAt": &graphql.Field{Type: graphql.String},
		},
	})
}

// Query Resolvers

func (s *Schema) resolveListRepositories(p graphql.ResolveParams) (interface{}, error) {
	limit := p.Args["limit"].(int)
	offset := p.Args["offset"].(int)

	if limit > 100 {
		limit = 100
	}
	if limit <= 0 {
		limit = 10
	}

	allRepos, err := s.giteaClient.ListRepositories()
	if err != nil {
		s.logger.WithError(err).Error("Failed to list repositories")
		return nil, fmt.Errorf("failed to list repositories: %w", err)
	}

	total := len(allRepos)
	start := offset
	end := offset + limit

	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	paginatedRepos := allRepos[start:end]

	return map[string]interface{}{
		"items":   s.convertGiteaReposToMap(paginatedRepos),
		"total":   total,
		"limit":   limit,
		"offset":  offset,
		"hasMore": end < total,
	}, nil
}

func (s *Schema) resolveSearchRepositories(p graphql.ResolveParams) (interface{}, error) {
	query := ""
	if q, ok := p.Args["query"].(string); ok {
		query = q
	}

	limit := p.Args["limit"].(int)
	offset := p.Args["offset"].(int)

	if limit > 100 {
		limit = 100
	}
	if limit <= 0 {
		limit = 10
	}

	// Fetch more to handle offset client-side
	fetchLimit := limit + offset + 50
	allRepos, err := s.giteaClient.SearchRepositories(query, fetchLimit)
	if err != nil {
		s.logger.WithError(err).Error("Failed to search repositories")
		return nil, fmt.Errorf("failed to search repositories: %w", err)
	}

	total := len(allRepos)
	start := offset
	end := offset + limit

	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	paginatedRepos := allRepos[start:end]

	return map[string]interface{}{
		"items":   s.convertGiteaReposToMap(paginatedRepos),
		"total":   total,
		"limit":   limit,
		"offset":  offset,
		"hasMore": end < total,
	}, nil
}

func (s *Schema) resolveGetRepository(p graphql.ResolveParams) (interface{}, error) {
	owner := p.Args["owner"].(string)
	name := p.Args["name"].(string)

	repo, err := s.giteaClient.GetRepository(owner, name)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get repository")
		return nil, fmt.Errorf("failed to get repository: %w", err)
	}

	return s.convertGiteaRepoToMap(repo), nil
}

func (s *Schema) resolveMyRepositories(p graphql.ResolveParams) (interface{}, error) {
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	limit := p.Args["limit"].(int)
	offset := p.Args["offset"].(int)

	if limit > 100 {
		limit = 100
	}
	if limit <= 0 {
		limit = 10
	}

	repos, err := s.giteaService.GetUserRepositories(p.Context, user, token)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get user repositories")
		return nil, fmt.Errorf("failed to get repositories: %w", err)
	}

	convertedRepos := s.convertReposToModels(repos)
	total := len(convertedRepos)
	start := offset
	end := offset + limit

	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	paginatedRepos := convertedRepos[start:end]

	return map[string]interface{}{
		"items":   paginatedRepos,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
		"hasMore": end < total,
	}, nil
}

func (s *Schema) resolveDeleteRepository(p graphql.ResolveParams) (interface{}, error) {
	owner := p.Args["owner"].(string)
	name := p.Args["name"].(string)

	err := s.giteaClient.DeleteRepository(owner, name)
	if err != nil {
		s.logger.WithError(err).Error("Failed to delete repository")
		return false, fmt.Errorf("failed to delete repository: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"owner": owner,
		"name":  name,
	}).Info("Repository deleted successfully")

	return true, nil
}

func (s *Schema) resolveUpdateRepository(p graphql.ResolveParams) (interface{}, error) {
	owner := p.Args["owner"].(string)
	name := p.Args["name"].(string)

	updates := make(map[string]interface{})
	if desc, ok := p.Args["description"].(string); ok {
		updates["description"] = desc
	}
	if private, ok := p.Args["private"].(bool); ok {
		updates["private"] = private
	}
	if branch, ok := p.Args["defaultBranch"].(string); ok {
		updates["default_branch"] = branch
	}

	repo, err := s.giteaClient.UpdateRepository(owner, name, updates)
	if err != nil {
		s.logger.WithError(err).Error("Failed to update repository")
		return nil, fmt.Errorf("failed to update repository: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"owner": owner,
		"name":  name,
	}).Info("Repository updated successfully")

	return s.convertGiteaRepoToMap(repo), nil
}

func (s *Schema) resolveRepositoryStats(p graphql.ResolveParams) (interface{}, error) {
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	stats, err := s.giteaService.GetRepositoryStats(p.Context, user, token)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get repository stats")
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	return s.convertStatsToModel(stats), nil
}

func (s *Schema) resolveHealth(p graphql.ResolveParams) (interface{}, error) {
	giteaHealthy := s.giteaClient.HealthCheck() == nil
	ldapHealthy := s.ldapClient.HealthCheck(p.Context) == nil

	status := "healthy"
	if !giteaHealthy || !ldapHealthy {
		status = "unhealthy"
	}

	return &models.HealthStatus{
		Status:      status,
		Timestamp:   time.Now().Unix(),
		Gitea:       giteaHealthy,
		LDAPManager: ldapHealthy,
	}, nil
}

// Helper functions

func (s *Schema) getUserFromContext(ctx context.Context) (*models.User, string, error) {
	// Get user from context (set by auth middleware)
	user, ok := ctx.Value("user").(*models.User)
	if !ok || user == nil {
		return nil, "", fmt.Errorf("unauthorized")
	}

	// Get token from context
	token, ok := ctx.Value("token").(string)
	if !ok {
		token = ""
	}

	return user, token, nil
}

// ExtractUserFromToken validates JWT and fetches user from LDAP Manager
func (s *Schema) ExtractUserFromToken(ctx context.Context, tokenString string) (*models.User, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	// Fetch full user details from LDAP Manager
	ldapUser, err := s.ldapClient.GetUser(ctx, claims.UID, tokenString)
	if err != nil {
		return nil, fmt.Errorf("failed to get user from LDAP Manager: %w", err)
	}

	// Convert to our User model
	return &models.User{
		UID:          ldapUser.UID,
		CN:           ldapUser.CN,
		SN:           ldapUser.SN,
		GivenName:    ldapUser.GivenName,
		Mail:         ldapUser.Mail,
		Department:   ldapUser.Department,
		UIDNumber:    ldapUser.UIDNumber,
		GIDNumber:    ldapUser.GIDNumber,
		HomeDir:      ldapUser.HomeDir,
		Repositories: ldapUser.Repositories,
		DN:           ldapUser.DN,
	}, nil
}

// Converter functions

func (s *Schema) convertRepoToModel(repo *gitea.Repository) *models.GiteaRepository {
	if repo == nil {
		return nil
	}

	return &models.GiteaRepository{
		ID:            repo.ID,
		Name:          repo.Name,
		FullName:      repo.FullName,
		Description:   repo.Description,
		Private:       repo.Private,
		Fork:          repo.Fork,
		HTMLURL:       repo.HTMLURL,
		SSHURL:        repo.SSHURL,
		CloneURL:      repo.CloneURL,
		DefaultBranch: repo.DefaultBranch,
		Language:      repo.Language,
		Stars:         repo.Stars,
		Forks:         repo.Forks,
		Size:          repo.Size,
		CreatedAt:     repo.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     repo.UpdatedAt.Format(time.RFC3339),
		Owner: models.RepositoryOwner{
			ID:        repo.Owner.ID,
			Login:     repo.Owner.Login,
			FullName:  repo.Owner.FullName,
			Email:     repo.Owner.Email,
			AvatarURL: repo.Owner.AvatarURL,
		},
	}
}

func (s *Schema) convertReposToModels(repos []*gitea.Repository) []*models.GiteaRepository {
	result := make([]*models.GiteaRepository, len(repos))
	for i, r := range repos {
		result[i] = s.convertRepoToModel(r)
	}
	return result
}

func (s *Schema) convertStatsToModel(stats *gitea.RepositoryStats) *models.RepositoryStats {
	if stats == nil {
		return nil
	}

	languages := make([]models.LanguageDistribution, 0, len(stats.Languages))
	for lang, count := range stats.Languages {
		languages = append(languages, models.LanguageDistribution{
			Language: lang,
			Count:    count,
		})
	}

	return &models.RepositoryStats{
		TotalCount:   stats.TotalCount,
		PrivateCount: stats.PrivateCount,
		PublicCount:  stats.PublicCount,
		Languages:    languages,
	}
}

// Helper function to convert Gitea repos to map format
func (s *Schema) convertGiteaReposToMap(repos []*gitea.Repository) []map[string]interface{} {
	result := make([]map[string]interface{}, len(repos))
	for i, repo := range repos {
		result[i] = s.convertGiteaRepoToMap(repo)
	}
	return result
}

func (s *Schema) convertGiteaRepoToMap(repo *gitea.Repository) map[string]interface{} {
	return map[string]interface{}{
		"id":            repo.ID,
		"name":          repo.Name,
		"fullName":      repo.FullName,
		"description":   repo.Description,
		"private":       repo.Private,
		"fork":          repo.Fork,
		"htmlUrl":       repo.HTMLURL,
		"sshUrl":        repo.SSHURL,
		"cloneUrl":      repo.CloneURL,
		"defaultBranch": repo.DefaultBranch,
		"language":      repo.Language,
		"stars":         repo.Stars,
		"forks":         repo.Forks,
		"size":          repo.Size,
		"createdAt":     repo.CreatedAt.Format(time.RFC3339),
		"updatedAt":     repo.UpdatedAt.Format(time.RFC3339),
		"owner": map[string]interface{}{
			"id":        repo.Owner.ID,
			"login":     repo.Owner.Login,
			"fullName":  repo.Owner.FullName,
			"email":     repo.Owner.Email,
			"avatarUrl": repo.Owner.AvatarURL,
		},
	}
}

// New Query Resolvers

func (s *Schema) resolveListBranches(p graphql.ResolveParams) (interface{}, error) {
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	owner := p.Args["owner"].(string)
	repo := p.Args["repo"].(string)
	page := p.Args["page"].(int)
	limit := p.Args["limit"].(int)

	// Enforce limits
	if limit > 500 {
		limit = 500
	}

	branches, err := s.giteaService.ListBranches(p.Context, owner, repo, user, token)
	if err != nil {
		s.logger.WithError(err).Error("Failed to list branches")
		return nil, fmt.Errorf("failed to list branches: %w", err)
	}

	// Client-side pagination
	total := len(branches)
	start := (page - 1) * limit
	end := start + limit

	if start >= total {
		return []*gitea.Branch{}, nil
	}
	if end > total {
		end = total
	}

	return branches[start:end], nil
}

func (s *Schema) resolveGetBranch(p graphql.ResolveParams) (interface{}, error) {
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	owner := p.Args["owner"].(string)
	repo := p.Args["repo"].(string)
	branch := p.Args["branch"].(string)

	branchInfo, err := s.giteaService.GetBranch(p.Context, owner, repo, branch, user, token)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get branch")
		return nil, fmt.Errorf("failed to get branch: %w", err)
	}

	return branchInfo, nil
}

func (s *Schema) resolveListCommits(p graphql.ResolveParams) (interface{}, error) {
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	owner := p.Args["owner"].(string)
	repo := p.Args["repo"].(string)
	page := p.Args["page"].(int)
	limit := p.Args["limit"].(int)

	// Enforce limits
	if limit > 100 {
		limit = 100
	}

	opts := &gitea.CommitListOptions{}
	if sha, ok := p.Args["sha"].(string); ok {
		opts.SHA = sha
	}
	if path, ok := p.Args["path"].(string); ok {
		opts.Path = path
	}

	commits, err := s.giteaService.ListCommits(p.Context, owner, repo, opts, user, token)
	if err != nil {
		s.logger.WithError(err).Error("Failed to list commits")
		return nil, fmt.Errorf("failed to list commits: %w", err)
	}

	// Client-side pagination
	total := len(commits)
	start := (page - 1) * limit
	end := start + limit

	if start >= total {
		return []*gitea.Commit{}, nil
	}
	if end > total {
		end = total
	}

	return commits[start:end], nil
}

func (s *Schema) resolveGetCommit(p graphql.ResolveParams) (interface{}, error) {
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	owner := p.Args["owner"].(string)
	repo := p.Args["repo"].(string)
	sha := p.Args["sha"].(string)

	commit, err := s.giteaService.GetCommit(p.Context, owner, repo, sha, user, token)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get commit")
		return nil, fmt.Errorf("failed to get commit: %w", err)
	}

	return commit, nil
}

func (s *Schema) resolveListTags(p graphql.ResolveParams) (interface{}, error) {
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	owner := p.Args["owner"].(string)
	repo := p.Args["repo"].(string)
	page := p.Args["page"].(int)
	limit := p.Args["limit"].(int)

	// Enforce limits
	if limit > 100 {
		limit = 100
	}

	tags, err := s.giteaService.ListTags(p.Context, owner, repo, user, token)
	if err != nil {
		s.logger.WithError(err).Error("Failed to list tags")
		return nil, fmt.Errorf("failed to list tags: %w", err)
	}

	// Client-side pagination
	total := len(tags)
	start := (page - 1) * limit
	end := start + limit

	if start >= total {
		return []*gitea.Tag{}, nil
	}
	if end > total {
		end = total
	}

	return tags[start:end], nil
}

// New Mutation Resolvers

func (s *Schema) resolveCreateRepository(p graphql.ResolveParams) (interface{}, error) {
	user, _, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	// Use default owner if not specified
	owner := s.config.GetDefaultOwner()
	if ownerArg, ok := p.Args["owner"].(string); ok && ownerArg != "" {
		owner = ownerArg
	}

	name := p.Args["name"].(string)

	req := &gitea.CreateRepositoryRequest{
		Name:    name,
		Private: false,
		AutoInit: true,
	}

	if desc, ok := p.Args["description"].(string); ok {
		req.Description = desc
	}
	if private, ok := p.Args["private"].(bool); ok {
		req.Private = private
	}
	if autoInit, ok := p.Args["autoInit"].(bool); ok {
		req.AutoInit = autoInit
	}
	if gitignores, ok := p.Args["gitignores"].(string); ok {
		req.Gitignores = gitignores
	}
	if license, ok := p.Args["license"].(string); ok {
		req.License = license
	}
	if readme, ok := p.Args["readme"].(string); ok {
		req.Readme = readme
	}
	if defaultBranch, ok := p.Args["defaultBranch"].(string); ok {
		req.DefaultBranch = defaultBranch
	}

	repo, err := s.giteaService.CreateRepository(p.Context, owner, req, user)
	if err != nil {
		s.logger.WithError(err).Error("Failed to create repository")
		return nil, fmt.Errorf("failed to create repository: %w", err)
	}

	return s.convertGiteaRepoToMap(repo), nil
}

func (s *Schema) resolveMigrateRepository(p graphql.ResolveParams) (interface{}, error) {
	user, _, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	cloneAddr := p.Args["cloneAddr"].(string)
	repoName := p.Args["repoName"].(string)

	// Use default owner if not specified
	repoOwner := s.config.GetDefaultOwner()
	if ownerArg, ok := p.Args["repoOwner"].(string); ok && ownerArg != "" {
		repoOwner = ownerArg
	}

	req := &gitea.MigrateRepositoryRequest{
		CloneAddr: cloneAddr,
		RepoName:  repoName,
		RepoOwner: repoOwner,
		Mirror:    false,
		Private:   false,
		Wiki:      true,
		Milestones: true,
		Labels:    true,
		Issues:    true,
		PullRequests: true,
		Releases:  true,
	}
	if mirror, ok := p.Args["mirror"].(bool); ok {
		req.Mirror = mirror
	}
	if private, ok := p.Args["private"].(bool); ok {
		req.Private = private
	}
	if description, ok := p.Args["description"].(string); ok {
		req.Description = description
	}
	if wiki, ok := p.Args["wiki"].(bool); ok {
		req.Wiki = wiki
	}
	if milestones, ok := p.Args["milestones"].(bool); ok {
		req.Milestones = milestones
	}
	if labels, ok := p.Args["labels"].(bool); ok {
		req.Labels = labels
	}
	if issues, ok := p.Args["issues"].(bool); ok {
		req.Issues = issues
	}
	if pullRequests, ok := p.Args["pullRequests"].(bool); ok {
		req.PullRequests = pullRequests
	}
	if releases, ok := p.Args["releases"].(bool); ok {
		req.Releases = releases
	}
	if authUsername, ok := p.Args["authUsername"].(string); ok {
		req.AuthUsername = authUsername
	}
	if authPassword, ok := p.Args["authPassword"].(string); ok {
		req.AuthPassword = authPassword
	}
	if authToken, ok := p.Args["authToken"].(string); ok {
		req.AuthToken = authToken
	}
	if service, ok := p.Args["service"].(string); ok {
		req.Service = service
	}

	repo, err := s.giteaService.MigrateRepository(p.Context, req, user)
	if err != nil {
		s.logger.WithError(err).Error("Failed to migrate repository")
		return nil, fmt.Errorf("failed to migrate repository: %w", err)
	}

	return s.convertGiteaRepoToMap(repo), nil
}

func (s *Schema) resolveForkRepository(p graphql.ResolveParams) (interface{}, error) {
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	owner := p.Args["owner"].(string)
	repo := p.Args["repo"].(string)
	organization := ""

	if org, ok := p.Args["organization"].(string); ok {
		organization = org
	}

	forkedRepo, err := s.giteaService.ForkRepository(p.Context, owner, repo, organization, user, token)
	if err != nil {
		s.logger.WithError(err).Error("Failed to fork repository")
		return nil, fmt.Errorf("failed to fork repository: %w", err)
	}

	return s.convertGiteaRepoToMap(forkedRepo), nil
}

func (s *Schema) resolveCreateBranch(p graphql.ResolveParams) (interface{}, error) {
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	owner := p.Args["owner"].(string)
	repo := p.Args["repo"].(string)
	branchName := p.Args["branchName"].(string)
	oldBranchName := p.Args["oldBranchName"].(string)

	branch, err := s.giteaService.CreateBranch(p.Context, owner, repo, branchName, oldBranchName, user, token)
	if err != nil {
		s.logger.WithError(err).Error("Failed to create branch")
		return nil, fmt.Errorf("failed to create branch: %w", err)
	}

	return branch, nil
}

func (s *Schema) resolveDeleteBranch(p graphql.ResolveParams) (interface{}, error) {
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	owner := p.Args["owner"].(string)
	repo := p.Args["repo"].(string)
	branch := p.Args["branch"].(string)

	err = s.giteaService.DeleteBranch(p.Context, owner, repo, branch, user, token)
	if err != nil {
		s.logger.WithError(err).Error("Failed to delete branch")
		return false, fmt.Errorf("failed to delete branch: %w", err)
	}

	return true, nil
}

func (s *Schema) resolveCreateTag(p graphql.ResolveParams) (interface{}, error) {
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	owner := p.Args["owner"].(string)
	repo := p.Args["repo"].(string)
	tagName := p.Args["tagName"].(string)
	target := p.Args["target"].(string)
	message := ""

	if msg, ok := p.Args["message"].(string); ok {
		message = msg
	}

	tag, err := s.giteaService.CreateTag(p.Context, owner, repo, tagName, target, message, user, token)
	if err != nil {
		s.logger.WithError(err).Error("Failed to create tag")
		return nil, fmt.Errorf("failed to create tag: %w", err)
	}

	return tag, nil
}

func (s *Schema) resolveDeleteTag(p graphql.ResolveParams) (interface{}, error) {
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	owner := p.Args["owner"].(string)
	repo := p.Args["repo"].(string)
	tag := p.Args["tag"].(string)

	err = s.giteaService.DeleteTag(p.Context, owner, repo, tag, user, token)
	if err != nil {
		s.logger.WithError(err).Error("Failed to delete tag")
		return false, fmt.Errorf("failed to delete tag: %w", err)
	}

	return true, nil
}

// ========================
// User Sync Resolvers
// ========================

func (s *Schema) resolveGetGiteaUser(p graphql.ResolveParams) (interface{}, error) {
	username := p.Args["username"].(string)
	return s.giteaService.GetGiteaUser(p.Context, username)
}

func (s *Schema) resolveSearchGiteaUsers(p graphql.ResolveParams) (interface{}, error) {
	query := p.Args["query"].(string)
	limit := p.Args["limit"].(int)
	return s.giteaService.SearchGiteaUsers(p.Context, query, limit)
}

func (s *Schema) resolveSyncLDAPUser(p graphql.ResolveParams) (interface{}, error) {
	uid := p.Args["uid"].(string)
	defaultPassword := p.Args["defaultPassword"].(string)

	// Get token from context
	user, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	// Get LDAP user
	ldapUser, err := s.ldapClient.GetUser(p.Context, uid, token)
	if err != nil {
		return nil, err
	}

	// Convert to models.User
	modelsUser := &models.User{
		UID:          ldapUser.UID,
		CN:           ldapUser.CN,
		SN:           ldapUser.SN,
		GivenName:    ldapUser.GivenName,
		Mail:         ldapUser.Mail,
		Department:   ldapUser.Department,
		UIDNumber:    ldapUser.UIDNumber,
		GIDNumber:    ldapUser.GIDNumber,
		HomeDir:      ldapUser.HomeDir,
		Repositories: ldapUser.Repositories,
	}

	// Sync to Gitea
	giteaUser, err := s.giteaService.SyncLDAPUserToGitea(p.Context, modelsUser, defaultPassword)
	if err != nil {
		return nil, err
	}

	s.logger.WithField("uid", uid).Info("Synced LDAP user to Gitea")
	_ = user // mark as used

	return giteaUser, nil
}

func (s *Schema) resolveSyncAllLDAPUsers(p graphql.ResolveParams) (interface{}, error) {
	defaultPassword := p.Args["defaultPassword"].(string)

	// Get token from context
	_, token, err := s.getUserFromContext(p.Context)
	if err != nil {
		return nil, err
	}

	// Sync all users
	giteaUsers, err := s.giteaService.SyncAllLDAPUsersToGitea(p.Context, token, defaultPassword)
	if err != nil {
		return nil, err
	}

	s.logger.WithField("count", len(giteaUsers)).Info("Synced all LDAP users to Gitea")

	return giteaUsers, nil
}

// ========================
// Issues Query Resolvers
// ========================

func (s *Schema) resolveListIssues(p graphql.ResolveParams) (interface{}, error) {
	owner := s.config.GetDefaultOwner()
	if ownerArg, ok := p.Args["owner"].(string); ok && ownerArg != "" {
		owner = ownerArg
	}

	repo := p.Args["repo"].(string)
	state := p.Args["state"].(string)
	page := p.Args["page"].(int)
	limit := p.Args["limit"].(int)

	var labels []string
	if labelsArg, ok := p.Args["labels"].([]interface{}); ok {
		for _, label := range labelsArg {
			if labelStr, ok := label.(string); ok {
				labels = append(labels, labelStr)
			}
		}
	}

	issues, err := s.giteaClient.ListIssues(owner, repo, state, labels, page, limit)
	if err != nil {
		return nil, err
	}

	return issues, nil
}

func (s *Schema) resolveGetIssue(p graphql.ResolveParams) (interface{}, error) {
	owner := s.config.GetDefaultOwner()
	if ownerArg, ok := p.Args["owner"].(string); ok && ownerArg != "" {
		owner = ownerArg
	}

	repo := p.Args["repo"].(string)
	number := int64(p.Args["number"].(int))

	issue, err := s.giteaClient.GetIssue(owner, repo, number)
	if err != nil {
		return nil, err
	}

	return issue, nil
}

func (s *Schema) resolveListIssueComments(p graphql.ResolveParams) (interface{}, error) {
	owner := s.config.GetDefaultOwner()
	if ownerArg, ok := p.Args["owner"].(string); ok && ownerArg != "" {
		owner = ownerArg
	}

	repo := p.Args["repo"].(string)
	number := int64(p.Args["number"].(int))

	comments, err := s.giteaClient.ListIssueComments(owner, repo, number)
	if err != nil {
		return nil, err
	}

	return comments, nil
}

func (s *Schema) resolveListLabels(p graphql.ResolveParams) (interface{}, error) {
	owner := s.config.GetDefaultOwner()
	if ownerArg, ok := p.Args["owner"].(string); ok && ownerArg != "" {
		owner = ownerArg
	}

	repo := p.Args["repo"].(string)
	page := p.Args["page"].(int)
	limit := p.Args["limit"].(int)

	labels, err := s.giteaClient.ListLabels(owner, repo, page, limit)
	if err != nil {
		return nil, err
	}

	return labels, nil
}

func (s *Schema) resolveListMilestones(p graphql.ResolveParams) (interface{}, error) {
	owner := s.config.GetDefaultOwner()
	if ownerArg, ok := p.Args["owner"].(string); ok && ownerArg != "" {
		owner = ownerArg
	}

	repo := p.Args["repo"].(string)
	state := p.Args["state"].(string)
	page := p.Args["page"].(int)
	limit := p.Args["limit"].(int)

	milestones, err := s.giteaClient.ListMilestones(owner, repo, state, page, limit)
	if err != nil {
		return nil, err
	}

	return milestones, nil
}

// ========================
// Issues Mutation Resolvers
// ========================

func (s *Schema) resolveCreateIssue(p graphql.ResolveParams) (interface{}, error) {
	owner := s.config.GetDefaultOwner()
	if ownerArg, ok := p.Args["owner"].(string); ok && ownerArg != "" {
		owner = ownerArg
	}

	repo := p.Args["repo"].(string)
	title := p.Args["title"].(string)

	req := &gitea.CreateIssueRequest{
		Title: title,
	}

	if body, ok := p.Args["body"].(string); ok {
		req.Body = body
	}

	if assignees, ok := p.Args["assignees"].([]interface{}); ok {
		for _, a := range assignees {
			if assignee, ok := a.(string); ok {
				req.Assignees = append(req.Assignees, assignee)
			}
		}
	}

	if labels, ok := p.Args["labels"].([]interface{}); ok {
		for _, l := range labels {
			if label, ok := l.(int); ok {
				req.Labels = append(req.Labels, int64(label))
			}
		}
	}

	if milestone, ok := p.Args["milestone"].(int); ok {
		req.Milestone = int64(milestone)
	}

	issue, err := s.giteaClient.CreateIssue(owner, repo, req)
	if err != nil {
		return nil, err
	}

	s.logger.WithField("issue_number", issue.Number).Info("Created issue")

	return issue, nil
}

func (s *Schema) resolveUpdateIssue(p graphql.ResolveParams) (interface{}, error) {
	owner := s.config.GetDefaultOwner()
	if ownerArg, ok := p.Args["owner"].(string); ok && ownerArg != "" {
		owner = ownerArg
	}

	repo := p.Args["repo"].(string)
	number := int64(p.Args["number"].(int))

	req := &gitea.UpdateIssueRequest{}

	if title, ok := p.Args["title"].(string); ok {
		req.Title = &title
	}

	if body, ok := p.Args["body"].(string); ok {
		req.Body = &body
	}

	if state, ok := p.Args["state"].(string); ok {
		req.State = &state
	}

	if assignees, ok := p.Args["assignees"].([]interface{}); ok {
		for _, a := range assignees {
			if assignee, ok := a.(string); ok {
				req.Assignees = append(req.Assignees, assignee)
			}
		}
	}

	if labels, ok := p.Args["labels"].([]interface{}); ok {
		for _, l := range labels {
			if label, ok := l.(int); ok {
				req.Labels = append(req.Labels, int64(label))
			}
		}
	}

	if milestone, ok := p.Args["milestone"].(int); ok {
		m := int64(milestone)
		req.Milestone = &m
	}

	issue, err := s.giteaClient.UpdateIssue(owner, repo, number, req)
	if err != nil {
		return nil, err
	}

	s.logger.WithField("issue_number", issue.Number).Info("Updated issue")

	return issue, nil
}

func (s *Schema) resolveCreateIssueComment(p graphql.ResolveParams) (interface{}, error) {
	owner := s.config.GetDefaultOwner()
	if ownerArg, ok := p.Args["owner"].(string); ok && ownerArg != "" {
		owner = ownerArg
	}

	repo := p.Args["repo"].(string)
	number := int64(p.Args["number"].(int))
	body := p.Args["body"].(string)

	req := &gitea.CreateIssueCommentRequest{
		Body: body,
	}

	comment, err := s.giteaClient.CreateIssueComment(owner, repo, number, req)
	if err != nil {
		return nil, err
	}

	s.logger.WithField("comment_id", comment.ID).Info("Created issue comment")

	return comment, nil
}

func (s *Schema) resolveCreateLabel(p graphql.ResolveParams) (interface{}, error) {
	owner := s.config.GetDefaultOwner()
	if ownerArg, ok := p.Args["owner"].(string); ok && ownerArg != "" {
		owner = ownerArg
	}

	repo := p.Args["repo"].(string)
	name := p.Args["name"].(string)
	color := p.Args["color"].(string)

	req := &gitea.CreateLabelRequest{
		Name:  name,
		Color: color,
	}

	if desc, ok := p.Args["description"].(string); ok {
		req.Description = desc
	}

	label, err := s.giteaClient.CreateLabel(owner, repo, req)
	if err != nil {
		return nil, err
	}

	s.logger.WithField("label_name", label.Name).Info("Created label")

	return label, nil
}

func (s *Schema) resolveCreateMilestone(p graphql.ResolveParams) (interface{}, error) {
	owner := s.config.GetDefaultOwner()
	if ownerArg, ok := p.Args["owner"].(string); ok && ownerArg != "" {
		owner = ownerArg
	}

	repo := p.Args["repo"].(string)
	title := p.Args["title"].(string)
	state := p.Args["state"].(string)

	req := &gitea.CreateMilestoneRequest{
		Title: title,
		State: state,
	}

	if desc, ok := p.Args["description"].(string); ok {
		req.Description = desc
	}

	milestone, err := s.giteaClient.CreateMilestone(owner, repo, req)
	if err != nil {
		return nil, err
	}

	s.logger.WithField("milestone_title", milestone.Title).Info("Created milestone")

	return milestone, nil
}
