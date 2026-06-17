// User Types
export interface User {
  id: string | number;
  email: string;
  firstName: string;
  lastName: string;
  role: UserRole;
  avatar?: string;
  phone?: string;
  company?: string;
  isActive?: boolean;
  experienceYears?: number;
  specialization?: string;
  primaryEquipment?: string;
  workTypes?: string;
  knownMachines?: string;
  createdAt: string;
  updatedAt: string;
}

export type UserRole = 'admin' | 'customer' | 'engineer';

export interface AuthTokens {
  accessToken: string;
  refreshToken: string;
}

// API response format (snake_case)
export interface ApiAuthTokens {
  access_token: string;
  refresh_token: string;
  expires_at?: string;
  token_type?: string;
}

export interface LoginCredentials {
  email: string;
  password: string;
}

export interface RegisterData {
  email: string;
  password: string;
  firstName: string;
  lastName: string;
  role: UserRole;
  phone?: string;
  company?: string;
}

// Machine Types (based on API documentation)
export interface Machine {
  id: number;
  owner_id?: number;
  name?: string;
  manufacturer: string;
  country: string;
  model: string;
  year: number;
  description?: string;
  serial_number: string;
  attachments: string[];
  archived: boolean;
  type?: string;
  status?: 'active' | 'maintenance' | 'out_of_service' | MachineStatus;
  approval_status?: 'pending' | 'approved';
  created_at: string;
  updated_at: string;
}

export type MachineStatus = 'operational' | 'under_maintenance' | 'out_of_order' | 'retired';

// Request Types (based on API response)
export interface RepairRequest {
  id: number;
  customer_id: number;
  machine_id: number;
  target_engineer_id?: number;
  source_availability_slot_id?: number;
  request_source?: RequestSource;
  title: string;
  description: string;
  status: RequestStatus;
  priority: RequestPriority;
  location: string;
  attachments: string[];
  budget?: number;
  deadline?: string;
  engineer_response_message?: string;
  engineer_proposed_price?: number;
  engineer_estimated_duration_hours?: number;
  engineer_proposed_start_date?: string;
  engineer_response_at?: string;
  created_at: string;
  updated_at: string;
  // Optional populated fields
  machine?: Machine;
  customer?: User;
  engineer?: User;
  offers?: Offer[];
  messages?: Message[];
}

export type RequestStatus =
  | 'pending'
  | 'active'
  | 'in_progress'
  | 'completed'
  | 'cancelled'
  | 'rejected';
export type RequestPriority = 'low' | 'medium' | 'high' | 'critical';
export type RequestSource = 'marketplace' | 'availability_slot';

export interface AvailabilityRequestResponseData {
  status: Extract<RequestStatus, 'active' | 'cancelled' | 'rejected'>;
  message: string;
  proposed_price?: number;
  estimated_duration_hours?: number;
  proposed_start_date?: string;
}

export interface CompleteWorkData {
  issues: string;
  resolution: string;
  work_performed: string;
  parts_used?: string[];
  actual_duration: number;
  cost: number;
  attachments?: string[];
  quality_rating?: number;
  customer_feedback?: string;
}

// Offer Types
export interface Offer {
  id: string | number;
  request_id: number;
  requestId: string | number;
  engineer_id: number;
  engineerId: string | number;
  engineer?: User;
  request?: RepairRequest;
  price: number;
  amount?: number;
  currency?: string;
  estimated_duration: number;
  estimatedDuration: string | number;
  description: string;
  start_date?: string;
  startDate?: string;
  status: OfferStatus;
  attachments?: string[];
  created_at: string;
  updated_at: string;
  createdAt?: string;
  updatedAt?: string;
}

export type OfferStatus = 'pending' | 'accepted' | 'rejected' | 'withdrawn';

export interface EngineerAvailabilitySlot {
  id: string;
  engineerId: string;
  startDate: string;
  endDate: string;
  serviceTypes: string[];
  machineIds: string[];
  machines: Machine[];
  note?: string;
  createdAt: string;
  updatedAt: string;
}

export interface CreateEngineerAvailabilityData {
  startDate: string;
  endDate: string;
  serviceTypes: string[];
  machineIds: string[];
  note?: string;
}

// Message Types
export interface Message {
  id: string;
  requestId: string;
  senderId: string;
  sender?: User;
  content: string;
  type: MessageType;
  attachments?: Document[];
  createdAt: string;
  readAt?: string;
}

export type MessageType = 'text' | 'image' | 'document' | 'system';

// Document Types
export interface Document {
  id: string;
  name: string;
  url: string;
  type: string;
  size: number;
  uploadedBy: string;
  createdAt: string;
}

// Repair History Types
export interface RepairHistory {
  id: string;
  requestId: string;
  request?: RepairRequest;
  engineerId: string;
  engineer?: User;
  description: string;
  cost: number;
  currency: string;
  startDate: string;
  endDate: string;
  warranty: number; // in months
  rating?: number;
  feedback?: string;
  images?: string[];
  documents?: Document[];
  createdAt: string;
}

// Notification Types
export interface Notification {
  id: string;
  userId: string;
  title: string;
  message: string;
  type: NotificationType;
  read: boolean;
  data?: Record<string, unknown>;
  createdAt: string;
}

export type NotificationType =
  | 'request_created'
  | 'offer_received'
  | 'offer_accepted'
  | 'message_received'
  | 'repair_completed'
  | 'system';

// API Response Types
export interface ApiResponse<T = unknown> {
  success: boolean;
  data?: T;
  message?: string;
  errors?: Record<string, string[]>;
}

export interface PaginatedResponse<T = unknown> {
  data: T[];
  items?: T[];
  total?: number;
  page?: number;
  pageSize?: number;
  totalPages?: number;
  pagination: {
    page: number;
    limit: number;
    total: number;
    totalPages: number;
  };
}

// Filter and Search Types
export interface MachineFilters {
  search?: string;
  manufacturer?: string;
  country?: string;
  model?: string;
  year?: number;
  year_from?: number;
  year_to?: number;
  archived?: boolean;
  approval_status?: 'pending' | 'approved';
}

export interface RequestFilters {
  search?: string;
  status?: RequestStatus;
  priority?: RequestPriority;
  customer_id?: number;
  customerId?: number | string;
  engineer_id?: number;
  engineerId?: number | string;
  machine_id?: number;
  machineId?: number | string;
  target_engineer_id?: number;
  targetEngineerId?: number | string;
  source_availability_slot_id?: number;
  sourceAvailabilitySlotId?: number | string;
  request_source?: RequestSource;
  requestSource?: RequestSource;
  dateFrom?: string;
  dateTo?: string;
}

export interface OfferFilters {
  search?: string;
  status?: OfferStatus;
  requestId?: string;
  request_id?: number;
  engineerId?: string;
  engineer_id?: number;
  customerId?: string | number;
  customer_id?: number;
  priceFrom?: number;
  priceTo?: number;
  dateFrom?: string;
  dateTo?: string;
}

// Form Types
export interface CreateMachineForm {
  manufacturer: string;
  country: string;
  model: string;
  year: number;
  serial_number: string;
  description?: string;
  attachments?: string[];
}

export interface CreateRequestForm {
  machine_id: number;
  target_engineer_id?: number;
  source_availability_slot_id?: number;
  request_source?: RequestSource;
  title: string;
  description: string;
  priority: RequestPriority;
  location: string;
  budget?: number;
  deadline?: string;
  attachments?: string[];
}

export interface CreateOfferForm {
  request_id: number;
  price: number;
  description: string;
  estimated_duration: number;
  start_date: string;
  attachments?: string[];
}

// API Data Types
export type CreateMachineData = CreateMachineForm;
export type UpdateMachineData = Partial<CreateMachineForm>;

export type CreateRequestData = CreateRequestForm;
export type UpdateRequestData = Partial<CreateRequestForm>;

export type CreateOfferData = CreateOfferForm;
export type UpdateOfferData = Partial<CreateOfferForm>;

// Additional type aliases for consistency
export type Priority = RequestPriority;

// UI Types
export interface SelectOption {
  value: string;
  label: string;
}

export interface TableColumn<T = Record<string, unknown>> {
  key: keyof T;
  label: string;
  sortable?: boolean;
  render?: (value: T[keyof T], item: T) => React.ReactNode;
}

export interface TabItem {
  key: string;
  label: string;
  count?: number;
}
