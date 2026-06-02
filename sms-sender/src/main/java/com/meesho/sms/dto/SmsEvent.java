package com.meesho.sms.dto;

import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.NoArgsConstructor;

@Data
@AllArgsConstructor
@NoArgsConstructor
public class SmsEvent {
    private String phoneNumber;
    private String message;
    private String status;
}
