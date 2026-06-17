import {
  UserRole,
  MachineStatus,
  RequestStatus,
  RequestPriority,
  OfferStatus,
  MessageType,
  NotificationType,
} from '@/types';

// App Configuration
export const APP_CONFIG = {
  name: 'Baimir',
  description: 'Industrial Machine Repair Management Platform',
  version: '1.0.0',
  author: 'Baimir Team',
} as const;

// API Configuration
export const API_CONFIG = {
  baseURL: process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1',
  timeout: 30000,
  retries: 3,
} as const;

// Authentication
export const AUTH_CONFIG = {
  tokenKey: 'baimir_token',
  refreshTokenKey: 'baimir_refresh_token',
  userKey: 'baimir_user',
  tokenExpiry: 24 * 60 * 60 * 1000, // 24 hours
} as const;

// User Roles
export const USER_ROLES: Record<UserRole, { label: string; color: string }> = {
  admin: { label: 'Администратор', color: 'purple' },
  customer: { label: 'Клиент', color: 'blue' },
  engineer: { label: 'Инженер', color: 'green' },
} as const;

// Machine Statuses
export const MACHINE_STATUSES: Record<
  MachineStatus,
  { label: string; color: string; icon: string }
> = {
  operational: { label: 'Operational', color: 'green', icon: 'check_circle' },
  under_maintenance: { label: 'Under Maintenance', color: 'yellow', icon: 'build' },
  out_of_order: { label: 'Out of Order', color: 'red', icon: 'error' },
  retired: { label: 'Retired', color: 'gray', icon: 'archive' },
} as const;

// Request Statuses
export const REQUEST_STATUSES: Record<
  RequestStatus,
  { label: string; color: string; icon: string }
> = {
  pending: { label: 'Pending', color: 'yellow', icon: 'schedule' },
  active: { label: 'Active', color: 'blue', icon: 'progress_activity' },
  in_progress: { label: 'In Progress', color: 'blue', icon: 'progress_activity' },
  completed: { label: 'Completed', color: 'green', icon: 'check_circle' },
  cancelled: { label: 'Cancelled', color: 'gray', icon: 'cancel' },
  rejected: { label: 'Rejected', color: 'red', icon: 'block' },
} as const;

// Request Priorities
export const REQUEST_PRIORITIES: Record<
  RequestPriority,
  { label: string; color: string; icon: string }
> = {
  low: { label: 'Low', color: 'gray', icon: 'keyboard_arrow_down' },
  medium: { label: 'Medium', color: 'yellow', icon: 'remove' },
  high: { label: 'High', color: 'orange', icon: 'keyboard_arrow_up' },
  critical: { label: 'Critical', color: 'red', icon: 'priority_high' },
} as const;

// Offer Statuses
export const OFFER_STATUSES: Record<OfferStatus, { label: string; color: string; icon: string }> = {
  pending: { label: 'Pending', color: 'yellow', icon: 'schedule' },
  accepted: { label: 'Accepted', color: 'green', icon: 'check_circle' },
  rejected: { label: 'Rejected', color: 'red', icon: 'cancel' },
  withdrawn: { label: 'Withdrawn', color: 'gray', icon: 'undo' },
} as const;

// Message Types
export const MESSAGE_TYPES: Record<MessageType, { label: string; icon: string }> = {
  text: { label: 'Text', icon: 'chat' },
  image: { label: 'Image', icon: 'image' },
  document: { label: 'Document', icon: 'description' },
  system: { label: 'System', icon: 'info' },
} as const;

// Notification Types
export const NOTIFICATION_TYPES: Record<
  NotificationType,
  { label: string; icon: string; color: string }
> = {
  request_created: { label: 'Заявка создана', icon: 'add_circle', color: 'blue' },
  offer_received: { label: 'Новое предложение', icon: 'local_offer', color: 'green' },
  offer_accepted: { label: 'Предложение принято', icon: 'check_circle', color: 'green' },
  message_received: { label: 'Новое сообщение', icon: 'chat', color: 'blue' },
  repair_completed: { label: 'Ремонт завершён', icon: 'task_alt', color: 'green' },
  system: { label: 'Системное', icon: 'info', color: 'gray' },
} as const;

// File Upload
export const FILE_UPLOAD = {
  maxSize: 10 * 1024 * 1024, // 10MB
  allowedImageTypes: ['image/jpeg', 'image/png', 'image/webp'],
  allowedDocumentTypes: [
    'application/pdf',
    'application/msword',
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
  ],
  allowedTypes: [
    'image/jpeg',
    'image/png',
    'image/webp',
    'application/pdf',
    'application/msword',
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
  ],
} as const;

// Pagination
export const PAGINATION = {
  defaultLimit: 10,
  maxLimit: 100,
  limitOptions: [10, 25, 50, 100],
} as const;

// Navigation
export const NAVIGATION = {
  admin: [
    { key: 'dashboard', label: 'Главная', icon: 'dashboard', href: '/dashboard' },
    { key: 'machines', label: 'Оборудование', icon: 'precision_manufacturing', href: '/machines' },
    { key: 'requests', label: 'Все заявки', icon: 'list_alt', href: '/requests' },
    { key: 'users', label: 'Пользователи', icon: 'people', href: '/admin/users' },
    { key: 'settings', label: 'Настройки', icon: 'settings', href: '/admin/settings' },
  ],
  customer: [
    { key: 'dashboard', label: 'Главная', icon: 'dashboard', href: '/dashboard' },
    {
      key: 'machines',
      label: 'Моё оборудование',
      icon: 'precision_manufacturing',
      href: '/machines',
    },
    { key: 'engineers', label: 'Инженеры', icon: 'engineering', href: '/engineers' },
    { key: 'requests', label: 'Мои заявки', icon: 'list_alt', href: '/requests' },
    { key: 'history', label: 'История', icon: 'history', href: '/history' },
    { key: 'profile', label: 'Профиль', icon: 'person', href: '/profile' },
  ],
  engineer: [
    { key: 'dashboard', label: 'Главная', icon: 'dashboard', href: '/dashboard' },
    { key: 'browse-requests', label: 'Обзор заявок', icon: 'search', href: '/requests/browse' },
    {
      key: 'my-offers',
      label: 'Заявки от клиентов',
      icon: 'local_offer',
      href: '/offers/my',
    },
    { key: 'active-jobs', label: 'Свободные даты', icon: 'event_available', href: '/availability' },
    { key: 'history', label: 'История', icon: 'history', href: '/history' },
    { key: 'profile', label: 'Профиль', icon: 'person', href: '/profile' },
  ],
} as const;

// Theme
export const THEME = {
  colors: {
    primary: '#f97316',
    primaryLight: '#fff7ed',
    primaryDark: '#ea6c0a',
    backgroundLight: '#f6f7f8',
    backgroundDark: '#0d0d0d',
    surfaceLight: '#ffffff',
    surfaceDark: '#1a1a1a',
    textLight: '#1f2937',
    textDark: '#f5f5f5',
    textMutedLight: '#6b7280',
    textMutedDark: '#9ca3af',
    borderLight: '#e5e7eb',
    borderDark: '#2a2a2a',
    success: '#10b981',
    warning: '#f59e0b',
    error: '#ef4444',
    info: '#3b82f6',
  },
  fonts: {
    display: 'Inter, sans-serif',
    sans: 'Inter, sans-serif',
  },
  borderRadius: {
    sm: '0.25rem',
    default: '0.5rem',
    lg: '0.75rem',
    xl: '1rem',
    full: '9999px',
  },
} as const;

// Validation
export const VALIDATION = {
  email: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
  phone: /^\+?[\d\s\-\(\)]+$/,
  password: {
    minLength: 8,
    requireUppercase: true,
    requireLowercase: true,
    requireNumbers: true,
    requireSpecialChars: false,
  },
} as const;

// Date Formats
export const DATE_FORMATS = {
  short: 'MMM dd, yyyy',
  long: 'MMMM dd, yyyy',
  dateTime: 'MMM dd, yyyy HH:mm',
  time: 'HH:mm',
  iso: "yyyy-MM-dd'T'HH:mm:ss.SSSxxx",
} as const;
