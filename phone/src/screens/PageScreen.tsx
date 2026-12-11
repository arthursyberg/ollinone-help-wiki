import React from 'react';
import {Text, View} from 'react-native';
import {sharedStyles} from '../theme';

export function PageScreen() {
  return (
    <View style={sharedStyles.container}>
      <Text style={sharedStyles.title}>Help Page</Text>
      <Text style={sharedStyles.body}>
        Select a Help Page from Contents to read it offline.
      </Text>
    </View>
  );
}
