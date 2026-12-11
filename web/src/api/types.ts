import type { components } from './generated/001'
import type { components as C002 } from './generated/002'
import type { components as C003 } from './generated/003'
import type { components as C004 } from './generated/004'

type Schemas = components['schemas']
type S2 = C002['schemas']
type S3 = C003['schemas']
type S4 = C004['schemas']

export type SessionInfo = Schemas['SessionInfo']
export type CurrentUser = Schemas['CurrentUser']
export type TenantSummary = Schemas['TenantSummary']
export type Tenant = Schemas['Tenant']
export type TenantUpdate = Schemas['TenantUpdate']
export type User = Schemas['User']
export type UserStatus = Schemas['UserStatus']
export type Role = Schemas['Role']
export type Permission = Schemas['Permission']
export type IndustryTemplate = Schemas['IndustryTemplate']
export type Currency = Schemas['Currency']
export type InvitationPreview = Schemas['InvitationPreview']
export type Problem = Schemas['Problem']
export type ValidationProblem = Schemas['ValidationProblem']
export type FieldError = Schemas['FieldError']
export type ErrorCode = Schemas['ErrorCode']
export type SuggestedAction = Schemas['SuggestedAction']
export type SignupRequest = Schemas['SignupRequest']
export type LoginRequest = Schemas['LoginRequest']
export type PasswordResetRequest = Schemas['PasswordResetRequest']
export type PasswordResetConfirmRequest = Schemas['PasswordResetConfirmRequest']
export type InvitationAcceptRequest = Schemas['InvitationAcceptRequest']
export type InvitationRequest = Schemas['InvitationRequest']
export type TokenRequest = Schemas['TokenRequest']
export type RoleChangeRequest = Schemas['RoleChangeRequest']
export type FieldErrorCode = FieldError['code']

// T-002-F101 (002/§12.2): aliases of the generated 002 types, never written by hand.
export type Money = Schemas['Money']
export type Stage = S2['Stage']
export type StageType = S2['StageType']
export type StageColor = S2['StageColor']
export type StageCreate = S2['StageCreate']
export type StageUpdate = S2['StageUpdate']
export type Category = S2['Category']
export type CategoryType = S2['CategoryType']
export type CategoryCreate = S2['CategoryCreate']
export type CatalogItem = S2['CatalogItem']
export type CatalogUnit = S2['CatalogUnit']
export type CatalogItemCreate = S2['CatalogItemCreate']
export type CatalogItemUpdate = S2['CatalogItemUpdate']
export type GrammaticalGender = S2['GrammaticalGender']
export type EntityLabel = S2['EntityLabel']
export type Labels = S2['Labels']
export type QuoteDefaults = S2['QuoteDefaults']

// T-003-F101 (003/ui.md §12.2): party contracts extend shared 001 money and permissions.
export type Party = S3['Party']
export type PartySummary = S3['PartySummary']
export type PartyList = S3['PartyList']
export type PartyRole = S3['PartyRole']
export type PartyKind = S3['PartyKind']
export type Phone = S3['Phone']
export type PhoneInput = S3['PhoneInput']
export type RoleAssignment = S3['RoleAssignment']
export type PartyCreate = S3['PartyCreate']
export type PartyUpdate = S3['PartyUpdate']
export type ReferencePay = S3['ReferencePay']
export type RoleAssign = S3['RoleAssign']
export type PayPeriod = S3['PayPeriod']
export type PossibleDuplicatesQuery = S3['PossibleDuplicatesQuery']
export type PossibleDuplicates = S3['PossibleDuplicates']
export type PossibleDuplicate = S3['PossibleDuplicate']
export type MatchField = S3['MatchField']
export interface PartyListFilters {
  q: string
  role: PartyRole | null
  includeArchived: boolean
}

// T-004-F101 (004/ui.md §12.2): project contracts; Money and Currency stay the 001 ones.
export type Project = S4['Project']
export type ProjectResult = S4['ProjectResult']
export type ProjectList = S4['ProjectList']
export type ProjectCreate = S4['ProjectCreate']
export type ProjectCapabilities = S4['Capabilities']
export type ProjectWarning = S4['WarningCode']
export type StageReference = S4['StageReference']
export type CustomerReference = S4['CustomerReference']
// T-004-F202/F203 (004/ui.md §12.1): identity corrections, stage moves, their histories and the balance.
export type ProjectUpdate = S4['ProjectUpdate']
export type StageMove = S4['StageMove']
export type RevisionRequest = S4['RevisionRequest']
export type StageChange = S4['StageChange']
export type StageChangeList = S4['StageChangeList']
export type CurrencyChange = S4['CurrencyChange']
export type CurrencyChangeList = S4['CurrencyChangeList']
export type FinanceSummary = S4['FinanceSummary']
export type SignedMoney = S4['SignedMoney']
// T-004-F301 (004/ui.md §12.1): the append-only log of a project.
export type Note = S4['Note']
export type NoteCreate = S4['NoteCreate']
export type NoteResult = S4['NoteResult']
export type NoteList = S4['NoteList']
export interface ProjectFilters {
  q: string
  customer_id: string | null
  stage_id: string | null
  status: 'all' | 'open' | 'closed'
  archived: 'exclude' | 'include' | 'only'
  overdue: boolean
}
// T-004-F401/F402 (004/ui.md §12.1, ADR-036): the private files of a project. Metadata only: no key,
// digest or original name; the bytes are read through the authenticated content route.
export type Attachment = S4['Attachment']
export type AttachmentList = S4['AttachmentList']
export type AttachmentResult = S4['AttachmentResult']
