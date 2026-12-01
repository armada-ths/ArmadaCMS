import {
  Create,
  CreateProps,
  DateTimeInput,
  SimpleForm,
  TextInput,
} from "react-admin";
import { RecruitmentTypeInput } from "./RecruitmentTypeInput";

export const RecruitmentPeriodCreate = (props: CreateProps) => (
  <Create {...props}>
    <SimpleForm>
      <TextInput source="nameSv" label="name (Swedish)" fullWidth />
      <TextInput source="name" fullWidth />
      <RecruitmentTypeInput />
      <TextInput source="link" fullWidth />
      <DateTimeInput source="startDate" />
      <DateTimeInput source="endDate" />
    </SimpleForm>
  </Create>
);
