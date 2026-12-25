package entity

import (
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	IssueTitleMinLen      = 1
	IssueTitleMaxLen      = 200
	IssuePageDefaultSize  = 50
	IssuePageMaxSize      = 200
	CycleMembershipPage   = 2000
	IssueGroupPageMaxSize = 50
	IssueGroupSeekFloor   = 4000
)

var (
	ErrIssueNotFound       = errors.New("issue not found")
	ErrIssueCursorInvalid  = errors.New("issue cursor is invalid")
	ErrIssueReferenceTaken = errors.New("issue reference already used in this workspace")
)

type IssueState struct {
	ID       uuid.UUID
	Name     string
	Category StateCategory
	Position int
}

type IssueProgress struct {
	NotStarted int
	Active     int
	Complete   int
	Abandoned  int
}

func (p IssueProgress) Total() int {
	return p.NotStarted + p.Active + p.Complete + p.Abandoned
}

type ProjectIssueProgress struct {
	IssueProgress

	RaisedSinceStart int
}

func (p *IssueProgress) Add(category StateCategory, issues int) bool {
	switch category {
	case StateCategoryNotStarted:
		p.NotStarted += issues
	case StateCategoryActive:
		p.Active += issues
	case StateCategoryComplete:
		p.Complete += issues
	case StateCategoryAbandoned:
		p.Abandoned += issues
	default:
		return false
	}

	return true
}

type Issue struct {
	ID            uuid.UUID
	WorkspaceID   uuid.UUID
	TeamID        uuid.UUID
	TeamKey       string
	ReferenceKey  string
	State         IssueState
	Labels        []Label
	Number        int
	Version       int
	FieldVersions map[string]int
	// SCMAutomationSuppressed is the escape hatch. There is always an issue whose rule is
	// wrong, and without one the team's only remedy is switching automation off for everyone.
	SCMAutomationSuppressed bool
	Title                   string
	Description             string
	DescriptionDoc          Document
	Priority                IssuePriority
	AssigneeAccountID       uuid.UUID
	AssigneeName            string
	Estimate                int
	DueOn                   string
	StateEnteredAt          time.Time
	CompletedAt             *time.Time
	Status                  IssueStatus
	ArchivedAt              *time.Time
	ParentIssueID           uuid.UUID
	ParentReference         string
	Depth                   int
	CycleID                 uuid.UUID
	CycleNumber             int
	ProjectID               uuid.UUID
	ProjectName             string
	ProjectSlug             string
	Children                IssueProgress
	Blocked                 bool
	CreatedByAccountID      uuid.UUID
	TriageState             TriageState
	TriageSource            TriageSource
	TriageDecidedBy         uuid.UUID
	TriageDecidedName       string
	TriageDecidedAt         *time.Time
	CreatedAt               time.Time
	UpdatedAt               time.Time
	Rank                    string
	Origin                  *ImportOrigin
}

func IssueAuthor(source TriageSource, origin *ImportOrigin, fallback uuid.UUID) uuid.UUID {
	if source == TriageSourceEmail {
		return uuid.Nil
	}

	return OriginAuthor(origin, fallback)
}

func (i Issue) Waiting() bool {
	return i.TriageState.Waiting()
}

func (i Issue) Reference() string {
	return i.ReferenceKey + "-" + strconv.Itoa(i.Number)
}

var ErrIssueReferenceInvalid = errors.New("issue reference is not a team key and a number")

type IssueReference struct {
	Key    string
	Number int
}

func ParseIssueReference(raw string) (IssueReference, error) {
	key, digits, found := strings.Cut(strings.TrimSpace(raw), "-")
	if !found {
		return IssueReference{}, ErrIssueReferenceInvalid
	}

	key = strings.ToUpper(key)

	if !teamKeyPattern.MatchString(key) {
		return IssueReference{}, ErrIssueReferenceInvalid
	}

	number, err := strconv.Atoi(digits)
	if err != nil || number < 1 {
		return IssueReference{}, ErrIssueReferenceInvalid
	}

	return IssueReference{Key: key, Number: number}, nil
}

func ValidateIssueTitle(field, title string) FieldError {
	length := utf8.RuneCountInString(strings.TrimSpace(title))

	switch {
	case length < IssueTitleMinLen:
		return FieldError{Field: field, Code: ValidationCodeRequired}
	case length > IssueTitleMaxLen:
		return FieldError{Field: field, Code: ValidationCodeTooLong}
	default:
		return FieldError{}
	}
}

type IssuePage struct {
	Limit     int
	Statuses  []IssueStatus
	CycleID   *uuid.UUID
	ProjectID *uuid.UUID

	Text         SearchQuery
	Filter       *IssueFilter
	Sort         []IssueSort
	QueryCursor  *IssueQueryCursor
	PerGroup     int
	Waiting      bool
	Brief        bool
	MarkdownOnly bool
}

func (p IssuePage) Normalized() IssuePage {
	if p.PerGroup < 0 {
		p.PerGroup = 0
	}

	if p.PerGroup > IssueGroupPageMaxSize {
		p.PerGroup = IssueGroupPageMaxSize
	}

	if p.Limit <= 0 && p.PerGroup > 0 {
		p.Limit = IssuePageMaxSize
	}

	if p.Limit <= 0 {
		p.Limit = IssuePageDefaultSize
	}

	if p.Limit > IssuePageMaxSize {
		p.Limit = IssuePageMaxSize
	}

	return p
}

func (p IssuePage) Lookahead() IssuePage {
	p.Limit++

	return p
}
