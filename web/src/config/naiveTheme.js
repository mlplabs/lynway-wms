import { darkTheme } from 'naive-ui'

const sharedCommon = {
    fontFamily: "'Inter Variable', 'Inter', -apple-system, BlinkMacSystemFont, sans-serif",
    fontFamilyMono: "'JetBrains Mono', monospace",
    borderRadius: '6px',
    borderRadiusSmall: '4px',
    primaryColor: '#B87314',
    primaryColorHover: '#C97E18',
    primaryColorPressed: '#9E610E',
    primaryColorSuppl: '#B87314',

    DataTable: {
        thPaddingMedium: '12px 16px',
        tdPaddingMedium: '13px 16px',
        thFontWeight: '600'
    }
}

export const wmsDarkTheme = {
    base: darkTheme,
    overrides: {
        common: {
            ...sharedCommon,
            bodyColor: '#090908',
            cardColor: '#111110',
            modalColor: '#111110',
            popoverColor: '#181816',
            tableColor: '#111110',
            tableColorHover: '#181816',
            tableHeaderColor: '#181816',
            inputColor: '#090908',
            borderColor: '#262623',
            dividerColor: '#262623',
            textColorBase: '#F5F5F3',
            textColor1: '#F5F5F3',
            textColor2: '#A8A8A2',
            textColor3: '#6E6E68',
            successColor: '#2E9E5B',
            warningColor: '#B87314',
            errorColor: '#C94624'
        },
        Layout: {
            color: '#090908',
            siderColor: '#111110',
            headerColor: '#111110',
            siderBorderColor: '#262623',
            headerBorderColor: '#262623'
        },
        Button: {
            textColorPrimary: '#111110',
            textColorHoverPrimary: '#111110',
            textColorPressedPrimary: '#111110',
            fontWeightStrong: '600'
        }
    }
}

export const wmsLightTheme = {
    base: null,
    overrides: {
        common: {
            ...sharedCommon,
            primaryColorHover: '#9E610E',
            bodyColor: '#F4F4F1',
            cardColor: '#FFFFFF',
            modalColor: '#FFFFFF',
            popoverColor: '#FFFFFF',
            tableColor: '#FFFFFF',
            tableColorHover: '#EAEAE5',
            tableHeaderColor: '#EAEAE5',
            inputColor: '#FFFFFF',
            borderColor: '#DCDCD5',
            dividerColor: '#DCDCD5',
            textColorBase: '#1C1C19',
            textColor1: '#1C1C19',
            textColor2: '#5C5C56',
            textColor3: '#8C8C84',
            successColor: '#24824A',
            warningColor: '#B87314',
            errorColor: '#C94624'
        },
        Layout: {
            color: '#F4F4F1',
            siderColor: '#FFFFFF',
            headerColor: '#FFFFFF',
            siderBorderColor: '#DCDCD5',
            headerBorderColor: '#DCDCD5'
        },
        Button: {
            textColorPrimary: '#FFFFFF',
            textColorHoverPrimary: '#FFFFFF',
            textColorPressedPrimary: '#FFFFFF',
            fontWeightStrong: '600'
        }
    }
}
