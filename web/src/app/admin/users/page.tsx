'use client';

import { useMemo, useState } from 'react';
import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { Layout } from '@/components/layout';
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardHeader,
  Input,
  Modal,
  Select,
} from '@/components/ui';
import { useCreateUser, useDeleteUser, useUsers } from '@/hooks';
import { normalizeUser } from '@/lib/user-utils';
import { UserRole } from '@/types';

interface CreateUserForm {
  firstName: string;
  lastName: string;
  email: string;
  phone: string;
  company: string;
  role: UserRole;
  password: string;
}

const emptyCreateForm: CreateUserForm = {
  firstName: '',
  lastName: '',
  email: '',
  phone: '',
  company: '',
  role: 'customer',
  password: '',
};

type RoleFilter = '' | UserRole;

const roleBadgeVariant: Record<UserRole, 'default' | 'info' | 'success' | 'warning'> = {
  admin: 'warning',
  customer: 'info',
  engineer: 'success',
};

export default function AdminUsersPage() {
  const { user } = useAuth();
  const { t } = useLanguage();
  const [search, setSearch] = useState('');
  const [roleFilter, setRoleFilter] = useState<RoleFilter>('');
  const [deleteTargetId, setDeleteTargetId] = useState<string | null>(null);

  const filters = useMemo(
    () => ({
      search: search.trim() || undefined,
      role: roleFilter || undefined,
    }),
    [search, roleFilter]
  );

  const { data, isLoading, error } = useUsers(1, 100, filters);
  const deleteUserMutation = useDeleteUser();
  const createUserMutation = useCreateUser();

  const [showCreateModal, setShowCreateModal] = useState(false);
  const [createForm, setCreateForm] = useState<CreateUserForm>(emptyCreateForm);
  const [createErrors, setCreateErrors] = useState<Record<string, string>>({});
  const [createServerError, setCreateServerError] = useState<string | null>(null);

  const breadcrumbs = [
    {
      label: t.common.home,
      href: '/dashboard',
      icon: <span className="material-symbols-outlined text-sm">home</span>,
    },
    { label: t.users.title },
  ];

  if (user && user.role !== 'admin') {
    return (
      <Layout title={t.status.accessDenied} breadcrumbs={breadcrumbs}>
        <div className="py-12 text-center">
          <p className="text-text-muted-light dark:text-text-muted-dark">{t.status.noPermission}</p>
        </div>
      </Layout>
    );
  }

  const rawItems = (data as any)?.items ?? [];
  const users = rawItems.map((raw: any) => normalizeUser(raw));

  const roleOptions = [
    { value: '', label: t.users.allRoles },
    { value: 'admin', label: t.roles.admin },
    { value: 'customer', label: t.roles.customer },
    { value: 'engineer', label: t.roles.engineer },
  ];

  const formatDate = (iso: string) => {
    if (!iso) return '—';
    try {
      return new Date(iso).toLocaleDateString('ru-RU', {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
      });
    } catch {
      return iso;
    }
  };

  const openCreateModal = () => {
    setCreateForm(emptyCreateForm);
    setCreateErrors({});
    setCreateServerError(null);
    setShowCreateModal(true);
  };

  const closeCreateModal = () => {
    if (createUserMutation.isPending) return;
    setShowCreateModal(false);
    setCreateForm(emptyCreateForm);
    setCreateErrors({});
    setCreateServerError(null);
  };

  const handleCreateFieldChange = <K extends keyof CreateUserForm>(field: K, value: CreateUserForm[K]) => {
    setCreateForm(prev => ({ ...prev, [field]: value }));
    if (createErrors[field as string]) {
      setCreateErrors(prev => {
        const next = { ...prev };
        delete next[field as string];
        return next;
      });
    }
  };

  const validateCreateForm = (): boolean => {
    const errs: Record<string, string> = {};
    if (!createForm.firstName.trim()) errs.firstName = t.users.validationRequired;
    if (!createForm.lastName.trim()) errs.lastName = t.users.validationRequired;
    if (!createForm.email.trim()) {
      errs.email = t.users.validationRequired;
    } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(createForm.email.trim())) {
      errs.email = t.users.validationEmail;
    }
    if (!createForm.password) {
      errs.password = t.users.validationRequired;
    } else if (createForm.password.length < 8) {
      errs.password = t.users.validationPassword;
    }
    setCreateErrors(errs);
    return Object.keys(errs).length === 0;
  };

  const handleCreateSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!validateCreateForm()) return;

    setCreateServerError(null);
    try {
      await createUserMutation.mutateAsync({
        firstName: createForm.firstName.trim(),
        lastName: createForm.lastName.trim(),
        email: createForm.email.trim(),
        phone: createForm.phone.trim() || undefined,
        company: createForm.company.trim() || undefined,
        role: createForm.role,
        password: createForm.password,
      });
      setShowCreateModal(false);
      setCreateForm(emptyCreateForm);
      setCreateErrors({});
    } catch (err: any) {
      setCreateServerError(err?.message || t.users.createError);
    }
  };

  const handleConfirmDelete = async () => {
    if (!deleteTargetId) return;
    try {
      await deleteUserMutation.mutateAsync(deleteTargetId);
      setDeleteTargetId(null);
    } catch (err) {
      console.error('Failed to delete user:', err);
    }
  };

  const createRoleOptions = [
    { value: 'customer', label: t.roles.customer },
    { value: 'engineer', label: t.roles.engineer },
    { value: 'admin', label: t.roles.admin },
  ];

  return (
    <Layout
      title={t.users.title}
      breadcrumbs={breadcrumbs}
      headerActions={
        <Button
          onClick={openCreateModal}
          leftIcon={<span className="material-symbols-outlined text-sm">add</span>}
        >
          {t.users.createTitle}
        </Button>
      }
    >
      <div className="space-y-6">
        <Card>
          <CardHeader>
            <p className="text-text-muted-light dark:text-text-muted-dark text-sm">
              {t.users.subtitle}
            </p>
          </CardHeader>
          <CardContent>
            <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
              <Input
                placeholder={t.users.searchPlaceholder}
                value={search}
                onChange={(e) => setSearch(e.target.value)}
              />
              <Select
                value={roleFilter}
                onValueChange={(value) => setRoleFilter(value as RoleFilter)}
                options={roleOptions}
                placeholder={t.users.filterByRole}
              />
              <div className="flex items-center justify-end gap-3 md:col-span-1">
                <span className="text-text-muted-light dark:text-text-muted-dark text-sm">
                  {t.users.total}:
                </span>
                <span className="text-text-light dark:text-text-dark text-lg font-semibold">
                  {(data as any)?.total ?? users.length}
                </span>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardContent className="p-0">
            {isLoading ? (
              <div className="py-12 text-center">
                <p className="text-text-muted-light dark:text-text-muted-dark">
                  {t.users.loading}
                </p>
              </div>
            ) : error ? (
              <div className="py-12 text-center">
                <p className="text-error">{t.users.errorLoad}</p>
              </div>
            ) : users.length === 0 ? (
              <div className="py-12 text-center">
                <div className="bg-primary/10 mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-full">
                  <span className="material-symbols-outlined text-primary text-3xl">people</span>
                </div>
                <p className="text-text-muted-light dark:text-text-muted-dark">{t.users.empty}</p>
              </div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                  <thead className="border-border-light dark:border-border-dark text-text-muted-light dark:text-text-muted-dark border-b text-xs uppercase">
                    <tr>
                      <th className="px-6 py-3 font-medium">{t.users.tableName}</th>
                      <th className="px-6 py-3 font-medium">{t.users.tableEmail}</th>
                      <th className="px-6 py-3 font-medium">{t.users.tablePhone}</th>
                      <th className="px-6 py-3 font-medium">{t.users.tableRole}</th>
                      <th className="px-6 py-3 font-medium">{t.users.tableCreated}</th>
                      <th className="px-6 py-3 text-right font-medium">{t.users.tableActions}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {users.map((u: any) => (
                      <tr
                        key={u.id}
                        className="border-border-light dark:border-border-dark hover:bg-primary/5 border-b transition-colors last:border-0"
                      >
                        <td className="text-text-light dark:text-text-dark px-6 py-3 font-medium">
                          {u.firstName || u.lastName
                            ? `${u.firstName} ${u.lastName}`.trim()
                            : '—'}
                        </td>
                        <td className="text-text-muted-light dark:text-text-muted-dark px-6 py-3">
                          {u.email || '—'}
                        </td>
                        <td className="text-text-muted-light dark:text-text-muted-dark px-6 py-3">
                          {u.phone || '—'}
                        </td>
                        <td className="px-6 py-3">
                          <Badge variant={roleBadgeVariant[u.role as UserRole] ?? 'default'}>
                            {t.roles[u.role as keyof typeof t.roles] ?? u.role}
                          </Badge>
                        </td>
                        <td className="text-text-muted-light dark:text-text-muted-dark px-6 py-3">
                          {formatDate(u.createdAt)}
                        </td>
                        <td className="px-6 py-3 text-right">
                          {String(u.id) !== String(user?.id) && (
                            <Button
                              variant="outline"
                              size="sm"
                              onClick={() => setDeleteTargetId(String(u.id))}
                              leftIcon={
                                <span className="material-symbols-outlined text-sm">delete</span>
                              }
                            >
                              {t.users.delete}
                            </Button>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <Modal
        isOpen={!!deleteTargetId}
        onClose={() => {
          if (!deleteUserMutation.isPending) setDeleteTargetId(null);
        }}
        title={t.users.confirmDelete}
        description={t.users.confirmDeleteDesc}
        size="sm"
      >
        <div className="flex justify-end gap-3 p-6">
          <Button
            type="button"
            variant="outline"
            onClick={() => setDeleteTargetId(null)}
            disabled={deleteUserMutation.isPending}
          >
            {t.common.cancel}
          </Button>
          <Button
            type="button"
            onClick={handleConfirmDelete}
            isLoading={deleteUserMutation.isPending}
            leftIcon={<span className="material-symbols-outlined text-sm">delete</span>}
          >
            {t.users.delete}
          </Button>
        </div>
      </Modal>

      <Modal
        isOpen={showCreateModal}
        onClose={closeCreateModal}
        title={t.users.createTitle}
        description={t.users.createSubtitle}
        size="lg"
      >
        <form onSubmit={handleCreateSubmit} className="space-y-6 p-6">
          {createServerError && (
            <div className="bg-error/10 border-error/30 text-error rounded-lg border px-4 py-3 text-sm">
              {createServerError}
            </div>
          )}

          <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
            <Input
              label={t.users.firstName}
              value={createForm.firstName}
              onChange={(e) => handleCreateFieldChange('firstName', e.target.value)}
              error={createErrors.firstName}
              required
            />
            <Input
              label={t.users.lastName}
              value={createForm.lastName}
              onChange={(e) => handleCreateFieldChange('lastName', e.target.value)}
              error={createErrors.lastName}
              required
            />
            <Input
              label={t.users.email}
              type="email"
              value={createForm.email}
              onChange={(e) => handleCreateFieldChange('email', e.target.value)}
              error={createErrors.email}
              required
            />
            <Input
              label={t.users.phone}
              value={createForm.phone}
              onChange={(e) => handleCreateFieldChange('phone', e.target.value)}
              placeholder="+7..."
            />
            <Input
              label={t.users.company}
              value={createForm.company}
              onChange={(e) => handleCreateFieldChange('company', e.target.value)}
            />
            <Select
              label={t.users.role}
              value={createForm.role}
              onValueChange={(value) => handleCreateFieldChange('role', value as UserRole)}
              options={createRoleOptions}
            />
            <div className="md:col-span-2">
              <Input
                label={t.users.password}
                type="password"
                value={createForm.password}
                onChange={(e) => handleCreateFieldChange('password', e.target.value)}
                error={createErrors.password}
                helperText={t.users.passwordHint}
                required
              />
            </div>
          </div>

          <div className="border-border-light dark:border-border-dark flex justify-end gap-3 border-t pt-4">
            <Button
              type="button"
              variant="outline"
              onClick={closeCreateModal}
              disabled={createUserMutation.isPending}
            >
              {t.common.cancel}
            </Button>
            <Button
              type="submit"
              isLoading={createUserMutation.isPending}
              leftIcon={<span className="material-symbols-outlined text-sm">add</span>}
            >
              {t.users.create}
            </Button>
          </div>
        </form>
      </Modal>
    </Layout>
  );
}
