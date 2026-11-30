'use client';

import { EyeIcon, EyeOffIcon, WandSparklesIcon } from 'lucide-react';
import { useState } from 'react';
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/shadcn/field';
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/shadcn/input-group';
import generatePassword from '@/util/generatePassword';

// PasswordInput is a Formik password field that can show its value and generate a strong password
export default function PasswordInput({ formik, name, label, description = null, generate = true, ...props }) {
    const [visible, setVisible] = useState(false);
    const error = formik.touched[name] && formik.errors[name];

    return (
        <Field data-invalid={Boolean(error)}>
            <FieldLabel htmlFor={name}>{label}</FieldLabel>
            <InputGroup>
                <InputGroupInput
                    id={name}
                    name={name}
                    type={visible ? 'text' : 'password'}
                    value={formik.values[name]}
                    onChange={formik.handleChange}
                    onBlur={formik.handleBlur}
                    aria-invalid={Boolean(error)}
                    className={visible ? 'font-mono' : ''}
                    {...props}
                />
                <InputGroupAddon align="inline-end">
                    {
                        generate
                            ? <InputGroupButton
                                size="icon-xs"
                                aria-label="Generate a password"
                                title="Generate a password"
                                onClick={() => {
                                    formik.setFieldValue(name, generatePassword());
                                    setVisible(true);
                                }}
                            >
                                <WandSparklesIcon />
                            </InputGroupButton>
                            : null
                    }
                    <InputGroupButton size="icon-xs" aria-label={visible ? 'Hide the password' : 'Show the password'} onClick={() => setVisible(!visible)}>
                        {visible ? <EyeOffIcon /> : <EyeIcon />}
                    </InputGroupButton>
                </InputGroupAddon>
            </InputGroup>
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