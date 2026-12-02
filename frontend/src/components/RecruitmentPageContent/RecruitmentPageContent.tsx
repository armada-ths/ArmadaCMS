import { Typography } from "@mui/material";
import {
  ArrayInput,
  AutocompleteInput,
  Datagrid,
  Edit,
  EditButton,
  ImageField,
  ImageInput,
  List,
  ReferenceInput,
  SimpleForm,
  SimpleFormIterator,
  TextField,
  TextInput,
  required,
  useRecordContext,
} from "react-admin";
import { MarkdownInput } from "../shared/MarkdownInput";

const formatStoredImage = (value: unknown) =>
  typeof value === "string" && value ? { src: value } : value;

export function RecruitmentPageContentList() {
  return (
    <List actions={false} pagination={false}>
      <Datagrid bulkActionButtons={false} rowClick="edit">
        <TextField source="id" label="Recruitment variant" />
        <EditButton />
      </Datagrid>
    </List>
  );
}

function CopyFields({
  source,
  label,
  markdown = false,
  requiredInEnglish = false,
}: {
  source: string;
  label: string;
  markdown?: boolean;
  requiredInEnglish?: boolean;
}) {
  return (["en", "sv"] as const).map((language) => {
    const props = {
      source: `${source}.${language}`,
      label: `${label} (${language === "en" ? "English" : "Swedish"})`,
      validate: language === "en" && requiredInEnglish ? required() : undefined,
      fullWidth: true,
    };
    return markdown ? (
      <MarkdownInput key={language} {...props} enableImageFeatures={false} />
    ) : (
      <TextInput key={language} {...props} />
    );
  });
}

function RecruitmentPageContentForm() {
  const record = useRecordContext();
  return (
    <SimpleForm>
      {record?.id === "ot" && (
        <CopyFields
          source="content.lead"
          label="Text above the photo carousel"
          markdown
        />
      )}
      <CopyFields source="content.heading" label="Introduction heading" />
      <CopyFields source="content.intro" label="Introduction" markdown />
      {record?.id !== "pg" && (
        <Typography variant="caption">
          Use {"mailto:{{hrEmail}}"} as the target of a Markdown link to the
          current Head of Human Resources.
        </Typography>
      )}
      <CopyFields
        source="content.rolesIntro"
        label="Available roles introduction"
        markdown
      />

      {record?.id === "pg" && (
        <>
          <Typography variant="h6">Project manager</Typography>
          <ReferenceInput source="pmProfileId" reference="profiles">
            <AutocompleteInput optionText="name" label="Organisation profile" />
          </ReferenceInput>
          <TextInput source="content.pm.name" label="Name override" fullWidth />
          <CopyFields source="content.pm.role" label="Role override" />
          <CopyFields source="content.pm.body" label="Profile text" markdown />
          <Typography variant="caption">
            Use {"{{pmFirstName}}"} for the selected name and{" "}
            {"mailto:{{pmEmail}}"} as the target of a Markdown link to the
            profile email.
          </Typography>
          <ImageInput
            source="pmImageUrl"
            label="Image override"
            format={formatStoredImage}
            accept={{ "image/*": [] }}
          >
            <ImageField source="src" />
          </ImageInput>

          <Typography variant="h6">Testimonial</Typography>
          <TextInput source="content.testimonial.name" label="Name" fullWidth />
          <CopyFields source="content.testimonial.role" label="Role" />
          <CopyFields
            source="content.testimonial.body"
            label="Quote"
            markdown
          />
          <ImageInput
            source="testimonialImageUrl"
            label="Testimonial image"
            format={formatStoredImage}
            accept={{ "image/*": [] }}
          >
            <ImageField source="src" />
          </ImageInput>
        </>
      )}

      <Typography variant="h6">FAQ</Typography>
      <ArrayInput
        source="content.faq"
        label="Questions"
        helperText={
          record?.id === "host"
            ? "Use {{fairDates}} in an answer to insert the current fair dates. For an optional parenthesised range, use ({{fairDates}})."
            : undefined
        }
      >
        <SimpleFormIterator fullWidth>
          <CopyFields source="question" label="Question" requiredInEnglish />
          <CopyFields
            source="answer"
            label="Answer"
            markdown
            requiredInEnglish
          />
        </SimpleFormIterator>
      </ArrayInput>
    </SimpleForm>
  );
}

export function RecruitmentPageContentEdit() {
  return (
    <Edit mutationMode="pessimistic">
      <RecruitmentPageContentForm />
    </Edit>
  );
}
