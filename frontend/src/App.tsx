import { Translations } from "./components/Translations/Translations";
import { TranslationDraftProvider } from "./components/Translations/drafts";
import {
  Admin,
  CustomRoutes,
  AppBar,
  Logout,
  Resource,
  Layout,
  UserMenu,
  defaultLightTheme,
  defaultDarkTheme,
} from "react-admin";
import { BulkDeleteButton } from "./components/BulkDeleteButton";
import { Route } from "react-router-dom";
import {
  PhotoEventList,
  PhotoEventCreate,
  PhotoEventEdit,
} from "./components/Photos/PhotoEvents";
import { PhotoModeration } from "./components/Photos/PhotoModeration";
import { dataProvider } from "./dataProvider";
import { UserList } from "./components/User/UserList";
import { UserCreate } from "./components/User/UserCreate";
import { UserEdit } from "./components/User/UserEdit";
import { ProfileList } from "./components/Profile/ProfileList";
import { ProfileCreate } from "./components/Profile/ProfileCreate";
import { ProfileEdit } from "./components/Profile/ProfileEdit";
import { TeamList } from "./components/Team/TeamList";
import { TeamCreate } from "./components/Team/TeamCreate";
import { TeamEdit } from "./components/Team/TeamEdit";
import { authProvider } from "./context/authProvider";
import { EmploymentCreate } from "./components/Employment/EmploymentCreate";
import { EmploymentEdit } from "./components/Employment/EmploymentEdit";
import { EmploymentList } from "./components/Employment/EmploymentList";
import { EventCreate } from "./components/Event/EventCreate";
import { EventEdit } from "./components/Event/EventEdit";
import { EventList } from "./components/Event/EventList";
import { ExhibitorCreate } from "./components/Exhibitor/ExhibitorCreate";
import { ExhibitorEdit } from "./components/Exhibitor/ExhibitorEdit";
import { ExhibitorList } from "./components/Exhibitor/ExhibitorList";
import { IndustryCreate } from "./components/Industry/IndustryCreate";
import { IndustryEdit } from "./components/Industry/IndustryEdit";
import { IndustryList } from "./components/Industry/IndustryList";
import { ProgramCreate } from "./components/Program/ProgramCreate";
import { ProgramEdit } from "./components/Program/ProgramEdit";
import { ProgramList } from "./components/Program/ProgramList";
import { FairDateList } from "./components/FairDate/FairDateList";
import { FairDateCreate } from "./components/FairDate/FairDateCreate";
import { FairDateEdit } from "./components/FairDate/FairDateEdit";
import { FeatureFlagList } from "./components/FeatureFlag/FeatureFlagList";
import { FeatureFlagEdit } from "./components/FeatureFlag/FeatureFlagEdit";
import { HighlightCardList } from "./components/HighlightCard/HighlightCardList";
import { HighlightCardCreate } from "./components/HighlightCard/HighlightCardCreate";
import { HighlightCardEdit } from "./components/HighlightCard/HighlightCardEdit";
import { RoleList } from "./components/Role/RoleList";
import { RoleCreate } from "./components/Role/RoleCreate";
import { RoleEdit } from "./components/Role/RoleEdit";
import {
  RecruitmentPageContentEdit,
  RecruitmentPageContentList,
} from "./components/RecruitmentPageContent/RecruitmentPageContent";
import { RecruitmentPeriodList } from "./components/RecruitmentPeriod/RecruitmentPeriodList";
import { RecruitmentPeriodCreate } from "./components/RecruitmentPeriod/RecruitmentPeriodCreate";
import { RecruitmentPeriodEdit } from "./components/RecruitmentPeriod/RecruitmentPeriodEdit";
import { RecruitmentRoleList } from "./components/RecruitmentRole/RecruitmentRoleList";
import { RecruitmentRoleCreate } from "./components/RecruitmentRole/RecruitmentRoleCreate";
import { RecruitmentRoleEdit } from "./components/RecruitmentRole/RecruitmentRoleEdit";
import { AuditLogList } from "./components/AuditLog/AuditLogList";
import { AuditLogShow } from "./components/AuditLog/AuditLogShow";
import { CustomLoginPage } from "./components/CustomLoginPage";
import { BlogpostList } from "./components/Blogpost/BlogpostList";
import { BlogpostCreate } from "./components/Blogpost/BlogpostCreate";
import { BlogpostEdit } from "./components/Blogpost/BlogpostEdit";
import { TimelineEntryList } from "./components/TimelineEntry/TimelineEntryList";
import { TimelineEntryCreate } from "./components/TimelineEntry/TimelineEntryCreate";
import { TimelineEntryEdit } from "./components/TimelineEntry/TimelineEntryEdit";
import { TimelineEraList } from "./components/TimelineEra/TimelineEraList";
import { TimelineEraCreate } from "./components/TimelineEra/TimelineEraCreate";
import { TimelineEraEdit } from "./components/TimelineEra/TimelineEraEdit";
import { ChangePasswordButton } from "./components/ChangePasswordButton";
import { Dashboard } from "./components/Dashboard/Dashboard";
import { ResourceMenu } from "./navigation/ResourceMenu";
import { RESOURCE_LABELS } from "./navigation/catalog";
import { ReactNode } from "react";
import { LoungeItemList } from "./components/LoungeItem/LoungeItemList";
import { LoungeItemCreate } from "./components/LoungeItem/LoungeItemCreate";
import { LoungeItemEdit } from "./components/LoungeItem/LoungeItemEdit";
import {
  LoungeOrderList,
  LoungeOrderShow,
} from "./components/LoungeOrder/LoungeOrders";

export const MyMenu = ResourceMenu;

const bulkDeleteDefaults = {
  RaDatagrid: { defaultProps: { bulkActionButtons: <BulkDeleteButton /> } },
};

const lightTheme = {
  ...defaultLightTheme,
  components: { ...defaultLightTheme.components, ...bulkDeleteDefaults },
};
const darkTheme = {
  ...defaultDarkTheme,
  components: { ...defaultDarkTheme.components, ...bulkDeleteDefaults },
};

const MyUserMenu = () => (
  <UserMenu>
    <ChangePasswordButton />
    <Logout />
  </UserMenu>
);

const MyAppBar = () => <AppBar userMenu={<MyUserMenu />} />;

export const MyLayout = ({ children }: { children?: ReactNode }) => (
  <TranslationDraftProvider>
    <Layout menu={MyMenu} appBar={MyAppBar}>
      {children}
    </Layout>
  </TranslationDraftProvider>
);

export const App = () => (
  <Admin
    basename="/admin"
    dataProvider={dataProvider}
    theme={lightTheme}
    darkTheme={darkTheme}
    authProvider={authProvider}
    layout={MyLayout}
    loginPage={CustomLoginPage}
    dashboard={Dashboard}
  >
    <CustomRoutes>
      <Route path="/translations" element={<Translations />} />
    </CustomRoutes>
    <Resource
      name="photoevents"
      options={{ label: RESOURCE_LABELS["photoevents"] }}
      list={PhotoEventList}
      create={PhotoEventCreate}
      edit={PhotoEventEdit}
    >
      <Route path=":id/photos" element={<PhotoModeration />} />
    </Resource>
    <Resource
      name="customusers"
      options={{ label: RESOURCE_LABELS["customusers"] }}
      list={UserList}
      create={UserCreate}
      edit={UserEdit}
    />
    <Resource
      name="profiles"
      options={{ label: RESOURCE_LABELS["profiles"] }}
      list={ProfileList}
      create={ProfileCreate}
      edit={ProfileEdit}
    />
    <Resource
      name="teams"
      options={{ label: RESOURCE_LABELS["teams"] }}
      list={TeamList}
      create={TeamCreate}
      edit={TeamEdit}
    />
    <Resource
      name="programs"
      options={{ label: RESOURCE_LABELS["programs"] }}
      list={ProgramList}
      create={ProgramCreate}
      edit={ProgramEdit}
    />
    <Resource
      name="industries"
      options={{ label: RESOURCE_LABELS["industries"] }}
      list={IndustryList}
      create={IndustryCreate}
      edit={IndustryEdit}
    />
    <Resource
      name="events"
      options={{ label: RESOURCE_LABELS["events"] }}
      list={EventList}
      create={EventCreate}
      edit={EventEdit}
    />
    <Resource
      name="exhibitors"
      options={{ label: RESOURCE_LABELS["exhibitors"] }}
      list={ExhibitorList}
      create={ExhibitorCreate}
      edit={ExhibitorEdit}
    />
    <Resource
      name="lounge-items"
      options={{ label: RESOURCE_LABELS["lounge-items"] }}
      list={LoungeItemList}
      create={LoungeItemCreate}
      edit={LoungeItemEdit}
    />
    <Resource name="lounge-categories" />
    <Resource
      name="lounge-orders"
      options={{ label: RESOURCE_LABELS["lounge-orders"] }}
      list={LoungeOrderList}
      show={LoungeOrderShow}
    />
    <Resource
      name="employments"
      options={{ label: RESOURCE_LABELS["employments"] }}
      list={EmploymentList}
      create={EmploymentCreate}
      edit={EmploymentEdit}
    />
    <Resource
      name="fairdates"
      options={{ label: RESOURCE_LABELS["fairdates"] }}
      list={FairDateList}
      create={FairDateCreate}
      edit={FairDateEdit}
    />
    <Resource
      name="featureflags"
      options={{ label: RESOURCE_LABELS["featureflags"] }}
      list={FeatureFlagList}
      edit={FeatureFlagEdit}
    />

    <Resource
      name="highlightcards"
      options={{ label: RESOURCE_LABELS["highlightcards"] }}
      list={HighlightCardList}
      create={HighlightCardCreate}
      edit={HighlightCardEdit}
    />

    <Resource
      name="roles"
      options={{ label: RESOURCE_LABELS["roles"] }}
      list={RoleList}
      create={RoleCreate}
      edit={RoleEdit}
    />

    <Resource
      name="recruitment-page-contents"
      options={{ label: RESOURCE_LABELS["recruitment-page-contents"] }}
      list={RecruitmentPageContentList}
      edit={RecruitmentPageContentEdit}
    />

    <Resource
      name="recruitmentperiods"
      options={{ label: RESOURCE_LABELS["recruitmentperiods"] }}
      list={RecruitmentPeriodList}
      create={RecruitmentPeriodCreate}
      edit={RecruitmentPeriodEdit}
    />

    <Resource
      name="recruitmentroles"
      options={{ label: RESOURCE_LABELS["recruitmentroles"] }}
      list={RecruitmentRoleList}
      create={RecruitmentRoleCreate}
      edit={RecruitmentRoleEdit}
    />

    <Resource
      name="auditlogs"
      options={{ label: RESOURCE_LABELS["auditlogs"] }}
      list={AuditLogList}
      show={AuditLogShow}
    />

    <Resource
      name="blogposts"
      options={{ label: RESOURCE_LABELS["blogposts"] }}
      list={BlogpostList}
      create={BlogpostCreate}
      edit={BlogpostEdit}
    />

    <Resource
      name="timeline-eras"
      options={{ label: RESOURCE_LABELS["timeline-eras"] }}
      list={TimelineEraList}
      create={TimelineEraCreate}
      edit={TimelineEraEdit}
    />
    <Resource
      name="timeline-entries"
      options={{ label: RESOURCE_LABELS["timeline-entries"] }}
      list={TimelineEntryList}
      create={TimelineEntryCreate}
      edit={TimelineEntryEdit}
    />
  </Admin>
);
