import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/shadcn/field';
import { Textarea } from '@/components/shadcn/textarea';

// FormTextarea is a labelled textarea bound to a Formik field, showing the field's error once it has been touched
export default function FormTextarea({
    formik,
    name,
    label,
    description = null,
    ...props
}) {
    const error = formik.touched[name] && formik.errors[name];

    return (
        <Field data-invalid={Boolean(error)}>
            <FieldLabel htmlFor={name}>{label}</FieldLabel>
            <Textarea
                id={name}
                name={name}
                value={formik.values[name]}
                onChange={formik.handleChange}
                onBlur={formik.handleBlur}
                aria-invalid={Boolean(error)}
                {...props}
            />
            {
                description
                    ? <FieldDescription>{description}</FieldDescription>
                    : null
            }
            {
                error
                    ? <FieldError>{error}</FieldError>
                    : null
            }
        </Field>
    );
}