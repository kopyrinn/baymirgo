'use client';

import { useAuth } from '@/contexts/AuthContext';
import { useLanguage } from '@/contexts/LanguageContext';
import { Layout } from '@/components/layout';
import { Card, CardHeader, CardContent, Badge } from '@/components/ui';
import { useMachineStats, useMachines, useRequestStats, useRequests, useUsers } from '@/hooks';
import type { Machine, RepairRequest, User } from '@/types';

export default function DashboardPage() {
  const { user } = useAuth();
  const { t, language } = useLanguage();
  const { data: machineStats, isLoading: machineStatsLoading } = useMachineStats();
  const requestStatsFilters =
    user?.role === 'customer' ? { customerId: user.id } : undefined;
  const { data: requestStats, isLoading: requestStatsLoading } = useRequestStats(
    requestStatsFilters,
    { enabled: Boolean(user) }
  );

  const isAdmin = user?.role === 'admin';
  const adminRequestsQuery = useRequests(1, 1000, undefined, { enabled: isAdmin });
  const adminApprovedMachinesQuery = useMachines(1, 1000, { approval_status: 'approved' });
  const adminPendingMachinesQuery = useMachines(1, 1000, { approval_status: 'pending' });
  const adminUsersQuery = useUsers(1, 1000, undefined, { enabled: isAdmin });

  if (!user) {
    return (
      <div className="bg-background-dark flex min-h-screen items-center justify-center">
        <div className="text-center">
          <h1 className="text-text-dark text-2xl font-bold">{t.status.accessDenied}</h1>
          <p className="text-text-muted-dark mt-2">{t.status.noPermission}</p>
        </div>
      </div>
    );
  }

  const dashboardText =
    language === 'kz'
      ? {
          welcome: `Қайта келгеніңізбен, ${user.firstName}!`,
          subtitle: 'Өнеркәсіптік жабдықтарыңыздың жалпы шолуы.',
          activeRequests: 'Белсенді өтінімдер',
          totalMachines: 'Барлық жабдықтар',
          completedRequests: 'Аяқталған өтінімдер',
          waitingResponse: 'Жауап күтіп тұр',
          accountInfo: 'Аккаунт туралы ақпарат',
          accountName: 'Аты',
          accountEmail: 'Email',
          accountRole: 'Рөлі',
          accountPhone: 'Телефон',
          accountCompany: 'Компания',
          accountStatus: 'Мәртебе',
          roleContent: {
            admin: {
              title: 'Әкімші мүмкіндіктері',
              items: [
                'Пайдаланушыларды басқару',
                'Жүйе баптауларын өзгерту',
                'Аналитика мен есептерді қарау',
                'Барлық өтінімдер мен ұсыныстарды бақылау',
              ],
            },
            customer: {
              title: 'Клиент мүмкіндіктері',
              items: [
                'Жөндеуге өтінім жасау',
                'Жабдықтарды жүргізу',
                'Инженер ұсыныстарын қарау',
                'Жөндеу барысын бақылау',
              ],
            },
            engineer: {
              title: 'Инженер мүмкіндіктері',
              items: [
                'Жөндеу өтінімдерін қарау',
                'Ұсыныстар жіберу',
                'Клиенттермен сөйлесу',
                'Жұмыс мәртебесін жаңарту',
              ],
            },
          },
        }
      : {
          welcome: `С возвращением, ${user.firstName}!`,
          subtitle: 'Обзор вашего промышленного оборудования.',
          activeRequests: 'Активные заявки',
          totalMachines: 'Всего оборудования',
          completedRequests: 'Завершённые заявки',
          waitingResponse: 'Ожидают ответа',
          accountInfo: 'Информация об аккаунте',
          accountName: 'Имя',
          accountEmail: 'Email',
          accountRole: 'Роль',
          accountPhone: 'Телефон',
          accountCompany: 'Компания',
          accountStatus: 'Статус',
          roleContent: {
            admin: {
              title: 'Права администратора',
              items: [
                'Управление пользователями',
                'Настройка системы',
                'Аналитика и отчёты',
                'Все заявки и предложения',
              ],
            },
            customer: {
              title: 'Возможности клиента',
              items: [
                'Создание заявок на ремонт',
                'Управление оборудованием',
                'Просмотр предложений инженеров',
                'Отслеживание ремонта',
              ],
            },
            engineer: {
              title: 'Возможности инженера',
              items: [
                'Просмотр заявок на ремонт',
                'Отправка предложений',
                'Общение с клиентами',
                'Обновление статуса ремонта',
              ],
            },
          },
        };

  const breadcrumbs = [
    {
      label: t.nav.dashboard,
      href: '/',
      icon: <span className="material-symbols-outlined text-sm">home</span>,
    },
  ];

  const roleNames: Record<string, string> = {
    admin: t.roles.admin,
    customer: t.roles.customer,
    engineer: t.roles.engineer,
  };

  const stats = [
    {
      label: dashboardText.activeRequests,
      value: requestStatsLoading ? '...' : requestStats?.inProgress || 0,
      icon: 'build',
      color: 'bg-primary/10 text-primary',
    },
    {
      label: dashboardText.totalMachines,
      value: machineStatsLoading ? '...' : machineStats?.total || 0,
      icon: 'precision_manufacturing',
      color: 'bg-success/10 text-success',
    },
    {
      label: dashboardText.completedRequests,
      value: requestStatsLoading ? '...' : requestStats?.completed || 0,
      icon: 'check_circle',
      color: 'bg-warning/10 text-warning',
    },
    {
      label: dashboardText.waitingResponse,
      value: requestStatsLoading ? '...' : requestStats?.pending || 0,
      icon: 'schedule',
      color: 'bg-info/10 text-info',
    },
  ];

  const content = dashboardText.roleContent[user.role];

  return (
    <Layout
      title={t.nav.dashboard}
      breadcrumbs={breadcrumbs}
    >
      <div className="space-y-6">
        <div className="flex items-center gap-4">
          <div className="bg-primary flex h-16 w-16 items-center justify-center rounded-xl text-white">
            <span className="material-symbols-outlined text-3xl">dashboard</span>
          </div>
          <div>
            <h1 className="text-text-dark text-3xl font-bold">{dashboardText.welcome}</h1>
            <p className="text-text-muted-dark">{dashboardText.subtitle}</p>
          </div>
        </div>

        {!isAdmin && (
          <div className="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-4">
            {stats.map(stat => (
              <Card key={stat.label}>
                <CardContent className="p-6">
                  <div className="flex items-center justify-between">
                    <div>
                      <p className="text-text-muted-dark text-sm font-medium">{stat.label}</p>
                      <p className="text-text-dark text-2xl font-bold">{stat.value}</p>
                    </div>
                    <div
                      className={`flex h-12 w-12 items-center justify-center rounded-lg ${stat.color}`}
                    >
                      <span className="material-symbols-outlined">{stat.icon}</span>
                    </div>
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        )}

        {isAdmin && (() => {
          const requestData = adminRequestsQuery.data as
            | { items?: RepairRequest[]; data?: RepairRequest[]; total?: number }
            | undefined;
          const approvedMachineData = adminApprovedMachinesQuery.data as
            | { items?: Machine[]; total?: number }
            | undefined;
          const pendingMachineData = adminPendingMachinesQuery.data as
            | { items?: Machine[]; total?: number }
            | undefined;
          const usersData = adminUsersQuery.data as { items?: User[]; total?: number } | undefined;

          const requestItems = requestData?.items ?? requestData?.data ?? [];
          const approvedMachineItems = approvedMachineData?.items ?? [];
          const pendingMachineItems = pendingMachineData?.items ?? [];
          const userItems = usersData?.items ?? [];

          const reqTotal = requestData?.total ?? requestItems.length;
          const reqPending = requestItems.filter(r => r.status === 'pending').length;
          const reqActive = requestItems.filter(
            r => r.status === 'active' || r.status === 'in_progress'
          ).length;
          const reqCompleted = requestItems.filter(r => r.status === 'completed').length;

          const machApproved =
            approvedMachineData?.total ?? approvedMachineItems.length;
          const machPending =
            pendingMachineData?.total ?? pendingMachineItems.length;
          const machTotal = machApproved + machPending;

          const usrTotal = usersData?.total ?? userItems.length;
          const usrAdmins = userItems.filter(u => u.role === 'admin').length;
          const usrCustomers = userItems.filter(u => u.role === 'customer').length;
          const usrEngineers = userItems.filter(u => u.role === 'engineer').length;

          const Tile = ({
            label,
            value,
            icon,
            accent,
          }: {
            label: string;
            value: number | string;
            icon: string;
            accent: string;
          }) => (
            <Card>
              <CardContent className="p-6">
                <div className="flex items-center justify-between gap-4">
                  <div>
                    <p className="text-text-muted-dark text-sm font-medium">{label}</p>
                    <p className="text-text-dark mt-1 text-2xl font-bold">{value}</p>
                  </div>
                  <div className={`flex h-12 w-12 items-center justify-center rounded-lg ${accent}`}>
                    <span className="material-symbols-outlined">{icon}</span>
                  </div>
                </div>
              </CardContent>
            </Card>
          );

          return (
            <div className="space-y-6">
              <section className="space-y-3">
                <h2 className="text-text-dark text-lg font-semibold">
                  {t.reports.requestsSection}
                </h2>
                <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-4">
                  <Tile
                    label={t.reports.requestsTotal}
                    value={reqTotal}
                    icon="assignment"
                    accent="bg-primary/10 text-primary"
                  />
                  <Tile
                    label={t.reports.requestsPending}
                    value={reqPending}
                    icon="schedule"
                    accent="bg-warning/10 text-warning"
                  />
                  <Tile
                    label={t.reports.requestsActive}
                    value={reqActive}
                    icon="engineering"
                    accent="bg-info/10 text-info"
                  />
                  <Tile
                    label={t.reports.requestsCompleted}
                    value={reqCompleted}
                    icon="check_circle"
                    accent="bg-success/10 text-success"
                  />
                </div>
              </section>

              <section className="space-y-3">
                <h2 className="text-text-dark text-lg font-semibold">
                  {t.reports.machinesSection}
                </h2>
                <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
                  <Tile
                    label={t.reports.machinesTotal}
                    value={machTotal}
                    icon="precision_manufacturing"
                    accent="bg-primary/10 text-primary"
                  />
                  <Tile
                    label={t.reports.machinesApproved}
                    value={machApproved}
                    icon="verified"
                    accent="bg-success/10 text-success"
                  />
                  <Tile
                    label={t.reports.machinesPending}
                    value={machPending}
                    icon="hourglass_top"
                    accent="bg-warning/10 text-warning"
                  />
                </div>
              </section>

              <section className="space-y-3">
                <h2 className="text-text-dark text-lg font-semibold">
                  {t.reports.usersSection}
                </h2>
                <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-4">
                  <Tile
                    label={t.reports.usersTotal}
                    value={usrTotal}
                    icon="group"
                    accent="bg-primary/10 text-primary"
                  />
                  <Tile
                    label={t.reports.usersAdmins}
                    value={usrAdmins}
                    icon="admin_panel_settings"
                    accent="bg-warning/10 text-warning"
                  />
                  <Tile
                    label={t.reports.usersCustomers}
                    value={usrCustomers}
                    icon="person"
                    accent="bg-info/10 text-info"
                  />
                  <Tile
                    label={t.reports.usersEngineers}
                    value={usrEngineers}
                    icon="construction"
                    accent="bg-success/10 text-success"
                  />
                </div>
              </section>
            </div>
          );
        })()}

        <Card>
          <CardHeader title={dashboardText.accountInfo} />
          <CardContent>
            <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
              <div>
                <label className="text-text-muted-dark mb-1 block text-sm font-medium">
                  {dashboardText.accountName}
                </label>
                <p className="text-text-dark">
                  {user.firstName} {user.lastName}
                </p>
              </div>
              <div>
                <label className="text-text-muted-dark mb-1 block text-sm font-medium">
                  {dashboardText.accountEmail}
                </label>
                <p className="text-text-dark">{user.email}</p>
              </div>
              <div>
                <label className="text-text-muted-dark mb-1 block text-sm font-medium">
                  {dashboardText.accountRole}
                </label>
                <Badge variant="primary">{roleNames[user.role] ?? user.role}</Badge>
              </div>
              {user.phone && (
                <div>
                  <label className="text-text-muted-dark mb-1 block text-sm font-medium">
                    {dashboardText.accountPhone}
                  </label>
                  <p className="text-text-dark">{user.phone}</p>
                </div>
              )}
              {user.company && (
                <div>
                  <label className="text-text-muted-dark mb-1 block text-sm font-medium">
                    {dashboardText.accountCompany}
                  </label>
                  <p className="text-text-dark">{user.company}</p>
                </div>
              )}
              <div>
                <label className="text-text-muted-dark mb-1 block text-sm font-medium">
                  {dashboardText.accountStatus}
                </label>
                <div className="flex items-center gap-2">
                  <Badge variant={user.isActive ? 'success' : 'error'} dot />
                  <span className="text-text-dark">
                    {user.isActive ? t.profile.active : t.profile.inactive}
                  </span>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>

        {content && (
          <Card>
            <CardHeader title={content.title} />
            <CardContent>
              <ul className="text-text-muted-dark list-inside list-disc space-y-2">
                {content.items.map(item => (
                  <li key={item}>{item}</li>
                ))}
              </ul>
            </CardContent>
          </Card>
        )}
      </div>
    </Layout>
  );
}
